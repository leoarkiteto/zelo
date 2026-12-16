# Tema claro e escuro

O zelo tem três opções de aparência: **Claro**, **Escuro** e **Sistema**.
Esta página explica como escolher uma e, mais abaixo, como escrever telas que
funcionem nos dois temas.

## Para quem usa o zelo

### Como escolher o tema

1. Entre no zelo e abra **Perfil** (`/profile`).
2. Na seção **Aparência**, clique em uma das opções:
   - **Claro**: sempre claro.
   - **Escuro**: sempre escuro.
   - **Sistema**: segue a configuração do seu dispositivo.
3. A página recarrega já com o tema escolhido.

### O que o Sistema faz

Com **Sistema**, o zelo acompanha o modo claro ou escuro do seu aparelho. Se
o seu celular passa para o modo escuro à noite, o zelo escurece junto, sem
você fazer nada. É a opção usada enquanto você não escolhe outra.

### Onde a escolha fica guardada

A escolha fica guardada **no navegador**, em um cookie chamado `zelo_theme`,
e não na sua conta. Na prática:

- Outro navegador ou outro dispositivo tem a sua própria escolha. Entrar com
  a mesma conta no celular não traz o tema do computador.
- Ela vale por um ano. Depois disso, volta para **Sistema**.
- Ela também vale na página de login e depois de sair da conta, porque o
  cookie não depende de você estar autenticado.
- Limpar os cookies do navegador apaga a escolha e volta para **Sistema**.

Exemplos:

- Quero o zelo escuro só no celular: abra o zelo no celular, vá em Perfil,
  Aparência, e escolha **Escuro**. No computador nada muda.
- Quero que o zelo siga o horário do meu celular: escolha **Sistema** e
  ative o modo escuro automático nas configurações do aparelho.
- Quero o zelo sempre claro, mesmo com o aparelho em modo escuro: escolha
  **Claro**.

### Impressão

A impressão é sempre clara, em qualquer tema. O recibo sai igual para quem
usa o tema escuro e para quem usa o claro.

### Navegadores compatíveis

Os temas dependem da função CSS `light-dark()`. Ela exige:

- Chrome 123 ou mais recente;
- Firefox 120 ou mais recente;
- Safari 17.5 ou mais recente.

Em navegadores mais antigos as cores quebram, **inclusive no tema claro**.
Atualize o navegador se a tela aparecer sem cores.

## Para quem desenvolve o zelo

### Como funciona

Cada cor do sistema de design é um token em `@theme`, em
`assets/css/input.css`, escrito como um par `light-dark(claro, escuro)`:

```css
--color-surface: light-dark(#ffffff, #14212d);
```

O tema só muda a propriedade `color-scheme` do elemento `<html>`. O layout
(`internal/shared/templates/organisms/layout.templ`) escreve o tema da
requisição em `data-theme`, e o CSS liga cada valor a um `color-scheme`:

```css
html[data-theme="light"]  { color-scheme: light; }
html[data-theme="dark"]   { color-scheme: dark; }
html[data-theme="system"] { color-scheme: light dark; }
```

Com `light dark`, o navegador escolhe pelo `prefers-color-scheme`, sem
JavaScript. Não há classes `dark:` nem JavaScript para trocar o tema.

### Escreva a interface com tokens

Use sempre os tokens, nunca cores fixas. Um token troca de valor sozinho com
o tema, uma cor fixa não.

| Em vez de | Use |
|---|---|
| `bg-white` | `bg-surface` |
| `bg-steel-500 text-white` | `bg-accent text-white` |
| `bg-ink-950 text-white` | `bg-ink-950 text-surface` |
| `#4090c0` direto no CSS | `var(--color-steel-500)` |

Exemplos reais, de `assets/css/input.css`:

```css
.card {
  @apply rounded-lg border border-chrome-200 bg-surface shadow-card;
}
.btn-primary {
  @apply bg-accent text-white hover:bg-accent-hover;
}
```

Por que `bg-accent` e não `bg-steel-500` sob texto branco: no tema escuro a
escala `steel` fica mais clara, e o texto branco perderia contraste. O
`accent` mantém um tom mais escuro nesse tema, com contraste de pelo menos 4,5
sob texto branco. No tema claro, os dois têm o mesmo valor. Use `accent` quando
o fundo é um preenchimento sólido com texto branco, e `steel` para links,
bordas e destaques.

Atenção: as escalas `ink`, `chrome` e `steel` se invertem no tema escuro. O
`ink-950`, por exemplo, é quase preto no claro e quase branco no escuro. Por
isso, fora da `.topbar`, nunca ponha `text-white` sobre um fundo dessas
escalas (`bg-ink-950 text-white` e `bg-chrome-700 text-white` ficam branco
sobre branco no tema escuro). Em um fundo que se inverte, use `text-surface`,
como faz `.page-link-current`. Para um fundo com texto branco, use `accent`.

Os tokens `canvas`, `surface`, `ink`, `chrome`, `steel`, `accent`, `scrim` e
os tons de `red`, `green` e `amber` usados pelo app já seguem o tema. Os
valores estão em [`design-system.md`](design-system.md).

### Adicionar um token

1. Em `assets/css/input.css`, dentro de `@theme`, declare o par:

   ```css
   --color-meu-token: light-dark(#valor-claro, #valor-escuro);
   ```

2. Use o token nas classes do Tailwind (`bg-meu-token`, `text-meu-token`).
3. Recompile o CSS e faça commit de `web/static/css/output.css`:

   ```sh
   make tailwind
   ```

Se precisar de uma escala do Tailwind que ainda não está em `@theme` (por
exemplo, outro tom de `red`), redefina o tom como um par `light-dark()` no
mesmo lugar, como já é feito para `--color-red-50`.

### Uma área que fica em um só tema

Algumas áreas não mudam com o tema. A barra superior (`.topbar`) é escura nos
dois. Ela fixa o `color-scheme` e, assim, todos os tokens dentro dela usam o
valor claro:

```css
.topbar {
  @apply flex h-16 shrink-0 items-center gap-3 bg-chrome-700 px-4 text-white md:px-6;
  color-scheme: light;
}
```

O `scrim` (a cortina atrás do menu no celular) segue a mesma ideia: é escuro
nos dois temas.

A impressão faz o mesmo: em `@media print`, `html[data-theme]` recebe
`color-scheme: light !important`.

### Ler o tema em Go

O middleware `middleware.WithTheme` lê o cookie `zelo_theme` e guarda o tema
no contexto da requisição. Um valor ausente ou inválido vira `theme.System`.
Em qualquer handler ou template, leia assim:

```go
import "github.com/leoarkiteto/zelo/internal/shared/theme"

t := theme.From(ctx) // theme.Light, theme.Dark ou theme.System
```

Um exemplo está no layout: `data-theme={ string(theme.From(ctx)) }`.

A escolha é gravada por `POST /profile/theme`, que define o cookie
`zelo_theme` com validade de um ano (`HttpOnly`, `SameSite=Lax`, e `Secure`
em produção). O formulário fica na seção Aparência de
`internal/features/profile/templates/profile.templ`.

Os textos da seção (`profile.theme_heading`, `profile.theme_light`,
`profile.theme_dark`, `profile.theme_system`, `profile.theme_hint`) passam
por `internal/shared/i18n`, como qualquer texto da interface.

### Como verificar

A spec `e2e/specs/theme.spec.ts` cobre o comportamento dos temas no
navegador. Rode só ela com:

```sh
make e2e E2E_ARGS=specs/theme.spec.ts
```

Para conferir o visual de uma tela nova, abra `/profile`, escolha **Escuro** e
percorra a tela. Procure por fundos brancos, texto sem contraste e cores que
não mudaram: quase sempre é uma cor fixa no lugar de um token.
