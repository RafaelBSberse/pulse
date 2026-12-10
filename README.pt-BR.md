# Pulso

Um companheiro de estudo auto-hospedado para quem toca guitarra e canta. Transforma um plano de treino estruturado em rotina diária: sessão guiada com timer, metrônomo com progressão automática de andamento, ritual de revisão semanal, fichas de músicas e um lembrete quando você ainda não treinou no dia.

É um único binário em Go com o app web embutido. Roda no seu servidor, instala como PWA no Android e no Windows e guarda tudo em um arquivo que você controla. Um usuário por servidor.

[English](README.md)

<p>
<img src="docs/img/today.png" width="24%" alt="Tela Hoje">
<img src="docs/img/metronome.png" width="24%" alt="Metrônomo e assistente 3 de 3">
<img src="docs/img/week.png" width="24%" alt="Semana do plano">
<img src="docs/img/review.png" width="24%" alt="Revisão semanal">
</p>

## O que faz

- **Hoje.** Calcula semana, dia e ciclo do plano a partir da data de início e mostra o foco e a sessão do dia.
- **Sessão guiada.** Timers de bloco calculados pelo relógio (recarregar a página ou bloquear o celular não perde nada), aviso a cada 3 a 5 minutos para trocar de exercício, pausas curtas, tela sempre acesa e um registro final com nota de voz e anotações. O "dia curto" segue a regra dos 45 minutos do plano.
- **Metrônomo.** Agendador Web Audio com lookahead, movido por um timer em worker, então não perde o ritmo em segundo plano. Clique em todos os tempos, só no 1 ou só no 2 e no 4. Subdivisões, qualquer compasso e tap tempo.
- **Assistente 3 de 3.** Começa o exercício em 70% do BPM da meta, sobe 5 BPM após 3 repetições limpas seguidas, desce 10 após 2 erros seguidos e guarda o melhor BPM limpo de cada exercício.
- **Revisão semanal.** O checklist de 9 itens com nota de 1 a 5 (máximo 45), até duas prioridades, os limites das simulações de show e um gráfico de evolução.
- **Músicas, plano, biblioteca e histórico.** Sua própria lista de músicas (você cadastra cada uma à mão: título, artista, duração, BPM com tap tempo, estágio), as 12 semanas e os ciclos temáticos seguintes, catálogo de exercícios e fundamentos, mapa de calor das últimas 26 semanas.
- **Lembretes.** O servidor confere o relógio no seu fuso e, se não houver treino registrado no dia, envia uma notificação Web Push nos horários configurados. Um webhook opcional (por exemplo um tópico do ntfy.sh) cobre aparelhos sem push no navegador.
- **Offline.** O app fica em cache; o que você registra sem conexão entra numa fila e é reenviado quando a conexão volta.
- Interface em **português e inglês**.

O conteúdo do treino não está fixo no código. Ele vive em um *pacote de conteúdo* (JSON) que o app lê, então o mesmo app pode rodar outros planos. Veja [docs/content-pack.md](docs/content-pack.md).

## Começando

```sh
git clone <este repositório> pulso && cd pulso
docker compose up -d --build
```

O servidor escuta em `127.0.0.1:8080`. Web Push e a instalação do PWA exigem HTTPS, então coloque um proxy reverso na frente:

- Caddy (certificados automáticos): [deploy/Caddyfile.example](deploy/Caddyfile.example)
- nginx: [deploy/nginx.conf.example](deploy/nginx.conf.example)

Abra o seu domínio e crie a conta (quem acessar primeiro cria, então faça isso logo). Em **Ajustes**, defina a data de início do plano e ative as notificações em cada aparelho que deve receber lembretes. O botão **Enviar teste** confere a entrega.

Troque `PULSO_VAPID_SUBJECT` no `docker-compose.yml` por um contato seu. Os serviços de push usam esse endereço para falar com você se o servidor se comportar mal.

Sem Docker: `make build` (precisa de Go 1.24 e Node 22) e depois `PULSO_DATA=./data ./bin/pulso`.

## Configuração

| Variável | Flag | Padrão | Significado |
|---|---|---|---|
| `PULSO_ADDR` | `-addr` | `:8080` | Endereço de escuta |
| `PULSO_DATA` | `-data` | `./data` | Pasta com o `pulso.json` |
| `PULSO_PACK` | `-pack` | embutido | Caminho de um pacote de conteúdo JSON |
| `PULSO_VAPID_SUBJECT` | `-vapid-subject` | `mailto:pulso@example.com` | Contato enviado aos serviços de push |
| `PULSO_TRUST_PROXY` | `-trust-proxy` | desligado (`1` liga) | Confia em `X-Forwarded-Proto` e `X-Forwarded-For`. Ligue só atrás do seu proxy reverso |

Comandos: `pulso passwd` redefine a senha (lê da entrada padrão ou de `PULSO_NEW_PASSWORD`), `pulso healthcheck` sai com 0 quando o servidor responde, `pulso -version`.

O resto (idioma, fuso, início do plano, horários e dias dos lembretes, webhook) é configurado dentro do app.

## Seus dados

Todo o estado fica em um arquivo, `pulso.json`, gravado de forma atômica (arquivo temporário, fsync, rename) com permissão 0600. As chaves VAPID do push ficam nele também: se você as perder, cada aparelho precisa ativar as notificações de novo. Faça cópia em **Ajustes, Exportar** (treinos, revisões, músicas, ajustes) ou copiando o arquivo com o servidor rodando.

## Segurança

- Uma única conta. A senha usa PBKDF2-HMAC-SHA256 (600.000 iterações). As sessões são tokens aleatórios guardados só como hash SHA-256, em cookie HttpOnly e SameSite=Lax (Secure atrás de HTTPS).
- O login tem limite de tentativas por endereço e global.
- Toda escrita exige o cabeçalho `X-Pulso`, que um site de outra origem não consegue enviar sem uma checagem CORS que o servidor nunca aprova.
- JSON estrito com limite de tamanho, validação de cada campo e uma Content Security Policy que só permite a origem do próprio app.
- O endereço do webhook é acessado pelo servidor. Quem define é o dono logado, mas se você expuser o servidor a outras pessoas, restrinja o tráfego de saída.

## Desenvolvimento

```sh
make test       # go vet + go test -race, depois typecheck + vitest
make dev-api    # terminal 1: API na :8080
make dev-web    # terminal 2: Vite, com proxy de /api
make pack       # refaz o pacote a partir de tools/docpack/source.md
```

O servidor Go usa só a biblioteca padrão (inclusive o Web Push: criptografia RFC 8291 e assinatura VAPID, conferidas com o vetor de teste da própria RFC). O frontend usa Vue 3, Pinia, vue-router, vue-i18n e Vite.

## Estado do projeto

Coberto por testes: armazenamento, autenticação, validação e fluxos da API, horário dos lembretes entre fusos, criptografia do push e VAPID, a progressão de andamento, o timer da sessão e a fila offline. O app compilado foi exercitado de ponta a ponta em Chromium sem interface (sessão, metrônomo, revisão, backup, troca de idioma, offline e reconexão).

Ainda não verificado em hardware real: a entrega de push pelos serviços do Google e da Microsoft, o build do Docker e a instalação em um Android e um PC Windows de verdade.

Ainda não feito: upload de gravações de áudio e player com forma de onda, fotos, gráficos de BPM por exercício, testes de nível e um armazenamento em SQLite. A tradução para inglês do conteúdo do pacote é parcial; o que falta aparece em português.

## Licença

MIT, veja [LICENSE](LICENSE). Criado por Rafael Basso Sberse; veja [AUTHORS.md](AUTHORS.md) para os contribuintes.
