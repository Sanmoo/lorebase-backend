# BookCatalog

Catálogo de livros com metadados normalizados a partir do Google Books API — a fonte da verdade sobre o conteúdo literário disponível na plataforma. Subdomínio de suporte (SUPPORTING_DOMAIN), como os demais catálogos.

## Language

**Book**:
Um item de catálogo que representa um livro — a obra como o usuário a encontra na plataforma, com metadados normalizados do Google Books.
_Avoid_: Volume, Edição, Título

**BookId**:
A identidade canônica de um Book: o volume ID do Google Books. Segue o padrão dos demais catálogos (ID do provider como identidade).
_Avoid_: ISBN

**ISBN**:
Atributo do Book (ISBN-13 quando disponível). Identifica a edição e é usado em busca, mas não é identidade — edições diferentes da mesma obra são o mesmo Book.
_Avoid_: BookId

**Genre**:
A categoria primária do livro (primeiro item de `categories` do Google Books), como string única — consistente com Series, Movie e Game. Alimenta a distribuição de gêneros do summary de discovery do UserTracking.
_Avoid_: Categories, Subjects, Tags
