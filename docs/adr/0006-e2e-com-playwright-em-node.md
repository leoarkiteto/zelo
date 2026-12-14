---
status: accepted
---

# Os testes E2E de navegador usam @playwright/test em Node

O zelo é Go-first (Principle VI da constituição), mas a suíte de integração em `tests/integration/` usa `httptest` e nunca executa JavaScript: as trocas de HTMX, o Alpine CSP e o histórico do navegador ficam sem teste. Decidimos criar uma camada E2E em `e2e/` com `@playwright/test` (Node), rodando só pelo `make e2e`, contra o binário real e um banco `zelo_e2e` descartável. O Playwright é tooling de desenvolvimento, como o Tailwind CLI: não entra no binário nem no navegador do usuário, por isso não contraria a restrição do Principle VI ao JavaScript da aplicação.

## Considered Options

- **playwright-go**: rejeitada porque não traz o runner (fixtures, paralelismo, retries, trace e relatório HTML), que teríamos de reconstruir em cima do `go test`, e acompanha o Playwright com atraso.
- **Só ampliar a suíte httptest**: rejeitada porque não executa JavaScript, que é justamente o que falta testar.

## Consequences

- O repositório passa a exigir Node (versão em `.nvmrc`) para rodar o e2e. O `package.json` só tem devDependencies, sem scripts: o Make continua a ser a porta de entrada.
- Os specs ficam em TypeScript, fora das regras de fronteira das features Go.
- A pasta `e2e/` (incluindo o helper Go `e2e/resetdb`) fica na raiz, fora do layout listado na constituição, e é excluída das fontes do Tailwind para não influenciar o CSS de produção.
