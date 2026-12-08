# AI log

How we use AI in this project, following Hive's AI policy for Module 2
and the module's AI guidelines. Each entry is committed together with
the code it describes.

## How to add an entry

- Add your entry at the **end of your own section**
- Numbers have a prefix: `P` for Polina, `A` for Alia (P1, P2... / A1, A2...)
- Keep it short (under a minute to write)
- If the AI generated a function with logic, write its spec card in
  [SPECS.md](SPECS.md) **before** generating, and note any mismatches here

Template:

```markdown
### P1. Short title

- **Asked:** what I asked the AI
- **Kept:** what I kept from the answer
- **Changed / rejected:** what I changed or rejected
- **Why:** the reason
- **Spec card:** link to SPECS.md section, or "none (no logic)"
```

## Polina

## P1. Multi-stage Dockerfile for backend

- **Asked:** how to reduce backend image size (single-stage was 1.49 GB).
- **Kept:** two-stage build (golang → alpine), CGO_ENABLED=0.
- **Changed/rejected:** I first put EXPOSE and CMD in the build stage — the
  final image had no CMD. Moved them to the final stage. Used absolute
  path /server in CMD instead of ./server.
- **Why:** only the last stage ends up in the image; Go binary doesn't
  need the Go toolchain to run. Result: 30 MB.

## Seva

## AI addition
