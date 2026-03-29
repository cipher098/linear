# New Project Kickoff

Fill in the sections below, then give this file to Claude with:
**"Build this. Follow ARCHITECTURE.md. Plan first, then execute the full plan without asking me anything."**

---

## The Idea

*Describe what this backend should do. Write as much or as little as you want — a few sentences is enough. Claude will derive all entities, APIs, and business rules from this.*

```
lets build a tool exactly like linear plan is to self host it in my comapny to remove cost of linear and it should feel very similar to linear so that transition is easy for team
```

---

## Must-Haves

*Anything specific you want to make sure is included or handled a certain way.*

```
boards, tickets, milestones, cycles, projects assigning to user view everyhting should be there exactly like linear
```

---

## Deviations from Standard Stack

*Only fill if you want something different from ARCHITECTURE.md. Otherwise leave blank.*

```
(e.g. "use Stripe instead of PhonePe", "no background jobs", "add WhatsApp notifications")
(leave blank = fully standard build)
```

---

> Claude will:
> 1. Draft a plan (entities, migrations, APIs, business rules, jobs) and print it
> 2. execute everything end to end without further prompts
> 3. Tick off the checklist below as it goes
> 4. Stop only when `go build` and `go test` both pass

---

## Build Checklist

- [ ] Plan approved
- [ ] go.mod + dependencies
- [ ] config/config.go
- [ ] Domain entities
- [ ] Port interfaces
- [ ] Apperrors
- [ ] Migrations (up + down)
- [ ] Repositories
- [ ] Use case services
- [ ] Use case unit tests
- [ ] HTTP handlers + swagger annotations
- [ ] Middleware + router
- [ ] Background worker
- [ ] External adapters
- [ ] main.go wiring
- [ ] .env.example + docker-compose.yml + Makefile
- [ ] `go build ./...` passes
- [ ] `go test ./...` passes
