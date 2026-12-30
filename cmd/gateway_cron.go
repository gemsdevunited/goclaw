package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/agent"
	"github.com/nextlevelbuilder/goclaw/internal/bus"
	"github.com/nextlevelbuilder/goclaw/internal/channels"
	"github.com/nextlevelbuilder/goclaw/internal/config"
	"github.com/nextlevelbuilder/goclaw/internal/cronexec"
	"github.com/nextlevelbuilder/goclaw/internal/outbounddelivery"
	"github.com/nextlevelbuilder/goclaw/internal/providers"
	"github.com/nextlevelbuilder/goclaw/internal/scheduler"
	"github.com/nextlevelbuilder/goclaw/internal/sessions"
	"github.com/nextlevelbuilder/goclaw/internal/store"
)

// makeCronJobHandler creates a cron job handler that routes through the scheduler's cron lane.
// This ensures per-session concurrency control (same job can't run concurrently)
// and integration with /stop, /stopall commands.
// cronHeartbeatWakeFn holds the heartbeat wake function, set after ticker creation.
// Safe because cron jobs only fire after Start(), well after this is set.
var cronHeartbeatWakeFn func(agentID string)

// cronCLISessionReset clears the Claude CLI on-disk session (.jsonl + CLAUDE.md)
// for a session key, mirroring the sessions.reset RPC. Indirected through a var
// so the stateless-reset behavior can be unit-tested without filesystem effects.
var cronCLISessionReset = providers.ResetCLISession

// cronTenantContext scopes a context to the job's tenant. It sets BOTH the
// tenant ID and the tenant SLUG: tenant-scoped filesystem paths
// (skills-store, workspace, media via config.TenantScopedDir) key off the
// slug, and resolve to an id-based path when the slug is absent — a different
// directory than where HTTP/WS upload materialized the files. Without the
// slug, a cron agent turn sees NONE of its tenant's managed skills. tenantStore
// may be nil (older wiring) — then only the tenant ID is set, preserving prior
// behavior. Master tenant needs no slug (TenantScopedDir returns the base).
func cronTenantContext(ctx context.Context, tenantStore store.TenantStore, tenantID uuid.UUID) context.Context {
	ctx = store.WithTenantID(ctx, tenantID)
	if tenantStore == nil || tenantID == uuid.Nil || tenantID == store.MasterTenantID {
		return ctx
	}
	tenant, err := tenantStore.GetTenant(ctx, tenantID)
	if err != nil || tenant == nil || tenant.Slug == "" {
		slog.Warn("cron: could not resolve tenant slug; tenant-scoped skills/workspace may be invisible",
			"tenant_id", tenantID, "error", err)
		return ctx
	}
	return store.WithTenantSlug(ctx, tenant.Slug)
}

func makeCronJobHandler(sched *scheduler.Scheduler, msgBus *bus.MessageBus, cfg *config.Config, channelMgr *channels.Manager, sessionMgr store.SessionStore, agentStore store.AgentStore, tenantStore store.TenantStore, providerStore store.ProviderStore, providerReg *providers.Registry, destinations outbounddelivery.DestinationSet) func(job *store.CronJob) (*store.CronJobResult, error) {
	return func(job *store.CronJob) (*store.CronJobResult, error) {
		executionID := job.ExecutionID
		if executionID == uuid.Nil {
			executionID = uuid.New()
			job.ExecutionID = executionID
		}
		if job.ExecutionStartedAt.IsZero() {
			job.ExecutionStartedAt = time.Now()
		}
		if job.Deliver {
			if dest, ok := destinations.Get(job.DeliverChannel); ok && dest.Sender == nil {
				return nil, fmt.Errorf("%s delivery is not configured", job.DeliverChannel)
			}
		}
		agentID := job.AgentID
		if agentID == "" && agentStore != nil {
			// Resolve real default agent from DB instead of using literal "default" string.
			tenantCtx := cronTenantContext(context.Background(), tenantStore, job.TenantID)
			if defaultAgent, err := agentStore.GetDefault(tenantCtx); err == nil {
				agentID = defaultAgent.AgentKey
			} else {
				agentID = cfg.ResolveDefaultAgentID()
			}
		} else if agentID == "" {
			agentID = cfg.ResolveDefaultAgentID()
		} else if id, err := uuid.Parse(agentID); err == nil && agentStore != nil {
			// Resolve agentKey from UUID so session key uses agentKey
			// (consistent with chat/WS/team paths, fixes cache invalidation mismatch).
			cronCtx := cronTenantContext(context.Background(), tenantStore, job.TenantID)
			if ag, err := agentStore.GetByID(cronCtx, id); err == nil {
				agentID = ag.AgentKey
			}
		} else {
			agentID = config.NormalizeAgentID(agentID)
		}

		sessionKey := sessions.BuildCronSessionKey(agentID, job.ID)
		channel := job.DeliverChannel
		if channel == "" {
			channel = "cron"
		}

		// Infer peer kind from the stored session metadata (group chats need it
		// so that tools like message can route correctly via group APIs).
		peerKind := resolveCronPeerKind(job)

		// Resolve channel type for system prompt context.
		channelType := resolveChannelType(channelMgr, channel)

		// Deterministic command payload: run the shell command in-process WITHOUT
		// an LLM/agent turn (zero model tokens). Gated by cron.command_enabled.
		// When TriggerAgentOnOutput is enabled, non-empty output (not NO_REPLY)
		// hands off into a normal agent turn with the command output appended.
		agentMessage := job.Payload.Message
		if job.Payload.IsCommand() {
			cmdResult, triggerAgent, err := runCommandCronJob(cfg, job, tenantStore, msgBus, peerKind, executionID, destinations)
			if err != nil || !triggerAgent {
				return cmdResult, err
			}
			agentMessage = buildCommandAgentPrompt(job.Payload.Message, cmdResult.Content)
		}

		// Build cron context so the agent knows delivery target and requester.
		var extraPrompt string
		if job.Deliver && job.DeliverChannel != "" && job.DeliverTo != "" {
			extraPrompt = fmt.Sprintf(
				"[Cron Job]\nThis is scheduled job \"%s\" (ID: %s).\n"+
					"Requester: user %s on channel \"%s\" (chat %s).\n"+
					"Your response will be automatically delivered to that chat — just produce the content directly.",
				job.Name, job.ID, job.UserID, job.DeliverChannel, job.DeliverTo,
			)
		} else {
			extraPrompt = fmt.Sprintf(
				"[Cron Job]\nThis is scheduled job \"%s\" (ID: %s), created by user %s.\n"+
					"Delivery is not configured — respond normally.",
				job.Name, job.ID, job.UserID,
			)
		}

		// Build context with tenant scope and timeout so agent loop events are
		// scoped correctly and a hung agent can't block the cron scheduler forever.
		jobTimeout := cfg.Cron.JobTimeoutDuration()
		cronCtx, cancelCron := context.WithTimeout(context.Background(), jobTimeout)
		defer cancelCron()
		cronCtx = cronTenantContext(cronCtx, tenantStore, job.TenantID)
		if job.Payload.CredentialUserID != "" {
			cronCtx = store.WithCredentialUserID(cronCtx, job.Payload.CredentialUserID)
		}

		// Reset the session before each STATELESS cron run so the run starts fresh:
		// no carried-over history (the whole point of stateless — saves tokens) and
		// no tool errors from a previous run polluting the context (#294). Clear BOTH
		// layers — the goclaw session store AND the Claude CLI's own on-disk session —
		// because a claude-cli agent resumes its .jsonl by a deterministic per-key
		// UUID and would otherwise replay the full accumulated history every run
		// regardless of this flag (i.e. "stateless" had no effect on what the model
		// actually sees). Stateful jobs (stateless=false) intentionally keep their
		// session across runs.
		//
		// NOTE: this condition was previously `!job.Stateless`, which inverted the
		// flag — stateless jobs accumulated unbounded history while stateful jobs were
		// wiped each run.
		if job.Stateless {
			if sessionMgr != nil {
				sessionMgr.Reset(cronCtx, sessionKey)
				sessionMgr.Save(cronCtx, sessionKey)
			}
			cronCLISessionReset("", sessionKey)
		}

		// Resolve per-job provider/model override (mirrors heartbeat). Unset → agent default.
		var providerOverride providers.Provider
		if job.ProviderID != nil && providerStore != nil && providerReg != nil {
			if provData, perr := providerStore.GetProvider(cronCtx, *job.ProviderID); perr == nil {
				if prov, gerr := providerReg.GetForTenant(job.TenantID, provData.Name); gerr == nil {
					providerOverride = prov
				} else {
					slog.Warn("cron.provider_not_in_registry", "job", job.ID, "provider_id", job.ProviderID, "error", gerr)
				}
			} else {
				slog.Warn("cron.provider_not_found", "job", job.ID, "provider_id", job.ProviderID, "error", perr)
			}
		}
		var modelOverride string
		if job.Model != nil {
			modelOverride = *job.Model

		}

		// Schedule through cron lane — scheduler handles agent resolution and concurrency.
		outCh := sched.Schedule(cronCtx, scheduler.LaneCron, agent.RunRequest{
			SessionKey:        sessionKey,
			Message:           agentMessage,
			Channel:           channel,
			ChannelType:       channelType,
			ChatID:            job.DeliverTo,
			PeerKind:          peerKind,
			UserID:            job.UserID,
			RunID:             fmt.Sprintf("cron:%s", job.ID),
			Stream:            false,
			ModelOverride:     modelOverride,
			ProviderOverride:  providerOverride,
			ExtraSystemPrompt: extraPrompt,
			TraceName:         fmt.Sprintf("Cron [%s] - %s", job.Name, agentID),
			TraceTags:         []string{"cron"},
		})

		// Block until the scheduled run completes or the timeout fires.
		var outcome scheduler.RunOutcome
		select {
		case outcome = <-outCh:
		case <-cronCtx.Done():
			return nil, fmt.Errorf("cron job %s timed out after %s", job.Name, jobTimeout)
		}
		if outcome.Err != nil {
			return nil, outcome.Err
		}

		result := outcome.Result

		// Registered destinations (e.g. Gemster Inbox) use their signed sender;
		// existing chat channels stay on the message bus.
		if !destinations.Has(job.DeliverChannel) {
			deliverCronOutput(msgBus, job, result.Content, result.Media, peerKind)
		}

		cronResult := &store.CronJobResult{
			Content: result.Content,
		}
		if result.Usage != nil {
			cronResult.InputTokens = result.Usage.PromptTokens
			cronResult.OutputTokens = result.Usage.CompletionTokens
		}

		if err := sendDestinationDelivery(cronCtx, job, executionID, result.Content, destinations); err != nil {
			return cronResult, err
		}

		// wakeMode: trigger heartbeat after cron job completes.
		// Use original job.AgentID (UUID) — cronHeartbeatWakeFn expects UUID for ticker.Wake().
		if job.WakeHeartbeat && cronHeartbeatWakeFn != nil {
			cronHeartbeatWakeFn(job.AgentID)
		}

		return cronResult, nil
	}
}

// deliverCronOutput publishes a cron job's output to the configured delivery
// channel, honoring the NO_REPLY sentinel. Shared by the agent-turn and the
// deterministic command-payload paths.
func deliverCronOutput(msgBus *bus.MessageBus, job *store.CronJob, content string, media []agent.MediaResult, peerKind string) {
	if job.Deliver && job.DeliverChannel != "" && job.DeliverTo != "" {
		if cronOutputContainsNoReplySentinel(content) {
			slog.Info("cron: suppressed delivery because output contained NO_REPLY",
				"job_id", job.ID,
				"job_name", job.Name,
				"channel", job.DeliverChannel,
				"to", job.DeliverTo,
				"content_len", len(content),
			)
			return
		}
		outMsg := bus.OutboundMessage{
			Channel: job.DeliverChannel,
			ChatID:  job.DeliverTo,
			Content: content,
		}
		if peerKind == "group" {
			outMsg.Metadata = map[string]string{"group_id": job.DeliverTo}
		}
		appendMediaToOutbound(&outMsg, media)
		msgBus.PublishOutbound(outMsg)
		return
	}
	if job.Deliver {
		slog.Warn("cron: delivery configured but channel/chatID missing — output discarded",
			"job_id", job.ID, "job_name", job.Name, "channel", job.DeliverChannel, "to", job.DeliverTo)
	}
}

// buildCommandAgentPrompt merges optional static agent instructions with the
// output emitted by a TriggerAgentOnOutput gate command.
func buildCommandAgentPrompt(instructions, cmdOutput string) string {
	trimmed := strings.TrimSpace(instructions)
	if trimmed == "" {
		return cmdOutput
	}
	return fmt.Sprintf("%s\n\n[Command Trigger Output]\n%s", trimmed, cmdOutput)
}

// runCommandCronJob executes a deterministic command-payload cron job in-process
// without an LLM turn. On success it normally delivers the command output (stdout,
// else stderr) like an agent turn and returns triggerAgent=false. When
// spec.TriggerAgentOnOutput is true, empty output or NO_REPLY ends the run with
// zero model tokens (triggerAgent=false), while non-empty output skips direct
// command delivery and returns triggerAgent=true so makeCronJobHandler invokes
// an agent turn. On failure it returns an error so the run is recorded as "error"
// and retried per cron.max_retries.
func runCommandCronJob(cfg *config.Config, job *store.CronJob, tenantStore store.TenantStore, msgBus *bus.MessageBus, peerKind string, executionID uuid.UUID, destinations outbounddelivery.DestinationSet) (*store.CronJobResult, bool, error) {
	if !cfg.Cron.CommandEnabled {
		return nil, false, fmt.Errorf("cron command payloads are disabled; set cron.command_enabled=true to allow them")
	}
	spec := job.Payload.Command
	if err := store.ValidateCronCommandSpec(spec); err != nil {
		return nil, false, err
	}

	cmdTimeout := cfg.Cron.CommandTimeoutDuration()
	if spec.TimeoutSeconds > 0 {
		cmdTimeout = time.Duration(spec.TimeoutSeconds) * time.Second
	}
	// The job timeout is a hard ceiling above the per-command timeout.
	ctx, cancel := context.WithTimeout(cronTenantContext(context.Background(), tenantStore, job.TenantID), cfg.Cron.JobTimeoutDuration())
	defer cancel()

	res := cronexec.Run(ctx, cronexec.Spec{
		Argv:            spec.Argv,
		Cwd:             spec.Cwd,
		Env:             spec.Env,
		Input:           spec.Input,
		Timeout:         cmdTimeout,
		NoOutputTimeout: time.Duration(spec.NoOutputTimeoutSeconds) * time.Second,
		OutputMaxBytes:  spec.OutputMaxBytes,
	})
	if res.Status != cronexec.StatusOK {
		return nil, false, res.Err
	}

	result := &store.CronJobResult{Content: res.Summary}
	if spec.TriggerAgentOnOutput {
		if strings.TrimSpace(res.Summary) == "" || cronOutputContainsNoReplySentinel(res.Summary) {
			return result, false, nil
		}
		return result, true, nil
	}

	if destinations.Has(job.DeliverChannel) {
		return result, false, sendDestinationDelivery(ctx, job, executionID, res.Summary, destinations)
	}
	deliverCronOutput(msgBus, job, res.Summary, nil, peerKind)
	return result, false, nil
}

func cronOutputContainsNoReplySentinel(content string) bool {
	return agent.IsSilentReply(content)
}

// resolveCronPeerKind infers peer kind from the cron job's user ID.
// Group cron jobs have userID prefixed with "group:" or "guild:" (set during job creation).
func resolveCronPeerKind(job *store.CronJob) string {
	if strings.HasPrefix(job.UserID, "group:") || strings.HasPrefix(job.UserID, "guild:") {
		return "group"
	}
	return ""
}

// firstLineAsTitle extracts a short title from a free-form agent body.
// The receiver enforces a 200-char cap.
func firstLineAsTitle(body string) string {
	body = strings.TrimSpace(body)
	if body == "" {
		return "(empty)"
	}
	if i := strings.IndexAny(body, "\r\n"); i >= 0 {
		body = body[:i]
	}
	runes := []rune(body)
	if len(runes) > 200 {
		body = string(runes[:200])
	}
	return body
}

func sendDestinationDelivery(ctx context.Context, job *store.CronJob, executionID uuid.UUID, body string, destinations outbounddelivery.DestinationSet) error {
	if !job.Deliver {
		return nil
	}
	dest, ok := destinations.Get(job.DeliverChannel)
	if !ok {
		return nil
	}
	if cronOutputContainsNoReplySentinel(body) {
		slog.Info("cron: suppressed destination delivery (NO_REPLY)",
			"job_id", job.ID, "destination", dest.Name, "execution_id", executionID)
		return nil
	}
	if dest.Sender == nil {
		return fmt.Errorf("%s delivery is not configured", dest.Name)
	}
	title := firstLineAsTitle(body)
	return dest.Sender.Send(ctx, outbounddelivery.Delivery{
		ID:         executionID.String(),
		TenantID:   job.TenantID,
		Recipient:  job.UserID,
		SourceKind: outbounddelivery.SourceCron,
		SourceID:   executionID.String(),
		Title:      title,
		Body:       body,
		CreatedAt:  job.ExecutionStartedAt,
	})
}
