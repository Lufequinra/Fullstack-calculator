# Suggested Git History

This project was built incrementally. If recreating the history from
scratch, the following commit sequence is recommended:

1. `chore: initialize project structure` — root README stub, .gitignore, directory layout
2. `feat(backend): scaffold Go module and REST server skeleton` — go.mod, cmd/server/main.go, health check
3. `feat(backend): implement calculator service and operation registry` — internal/service/calculator, internal/service
4. `feat(backend): add HTTP handlers and input validation` — internal/handlers, internal/models, middleware
5. `feat(frontend): scaffold Vite + React + TypeScript app` — package.json, vite.config.ts, tsconfig.json, App.tsx
6. `feat(frontend): build calculator UI and API layer` — components/Calculator.tsx, api/calculator.ts, hooks/useCalculator.ts
7. `test(backend): add table-driven unit tests for calculator and handlers`
8. `test(frontend): add component, hook, and API layer tests with Vitest`
9. `chore(docker): add Dockerfiles and docker-compose for full stack`
10. `docs: write comprehensive README with architecture and usage`
11. `chore: final cleanup and polish`
