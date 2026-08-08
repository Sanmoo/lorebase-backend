# Book media identity uses the provider volume ID, not ISBN

O catálogo de livros usa o volume ID do Google Books como `mediaId` do Book — o mesmo padrão dos outros catálogos (TMDB id para séries e filmes, IGDB id para jogos). O ISBN-13 é armazenado como atributo, não como identidade.

Consideramos ISBN-13 como identidade: é global, estável entre providers e é o identificador canônico do mundo editorial. Rejeitamos porque (1) ISBN é granular por edição — a mesma obra em capa dura, bolso e ebook viraria três mídias distintas e fragmentaria o tracking, que é sobre "o livro" do usuário; (2) o volume ID é o que a busca do Google Books retorna, mantendo o padrão único de catálogo dos demais serviços; (3) a granularidade de edição continua disponível como atributo para busca e exibição.

## Considered Options

- **Volume ID do Google Books como `mediaId`** (escolhido) — consistente com Series/Movie/Game; o que a busca retorna; deduplicação de edições delegada ao provider.
- **ISBN-13 como `mediaId`** — estável entre providers e edições canônicas, mas fragmenta a mesma obra em várias mídias e exige UX de desambiguação de edição.

## Consequences

Trocar de provider de metadados no futuro exigirá re-key das mídias trackeadas — mesmo custo e procedimento dos demais catálogos. A identidade de livros não é acoplada ao ISBN; se um dia houver necessidade de unificar edições, o atributo ISBN permite migração por agrupamento.
