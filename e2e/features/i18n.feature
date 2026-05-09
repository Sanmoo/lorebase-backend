# language: pt

Funcionalidade: Internacionalização
  Como usuário logado
  Quero receber resultados no meu idioma
  Para ter uma experiência localizada

  Contexto:
    Dado que estou autenticado no sistema

  # ── Verificação de idioma por GET /series/{id} ─────────────────────────
  # O overview retornado pelo TMDB difere entre idiomas. Único item na
  # resposta, sem problemas de ordenação.

  Cenário: Detalhes da série retornam em português com Accept-Language: pt-BR
    Quando faço `GET /series/1399` com header "Accept-Language: pt-BR"
    Então o status é `200`
    E o campo `overview` contém `Em uma terra onde os verões`

  Cenário: Detalhes da série retornam em inglês com Accept-Language: en-US
    Quando faço `GET /series/1399` com header "Accept-Language: en-US"
    Então o status é `200`
    E o campo `overview` contém `Seven noble families`

  Cenário: Detalhes sem header Accept-Language usam default (pt-BR)
    Quando faço `GET /series/1399`
    Então o status é `200`
    E o campo `overview` contém `Em uma terra onde os verões`

  # ── Verificação de idioma na busca ─────────────────────────────────────
  # A busca TMDB retorna resultados no idioma solicitado. A ordenação varia
  # por popularidade, então verificamos que a resposta inclui items com
  # overview sem depender de índice específico.

  Cenário: Busca funciona com Accept-Language: pt-BR
    Quando faço `GET /series?q=Game of Thrones` com header "Accept-Language: pt-BR"
    Então o status é `200`
    E o body da resposta contém:
    """
    {"items": [{"overview": "<any-string>"}]}
    """

  Cenário: Busca funciona com Accept-Language: en-US
    Quando faço `GET /series?q=Game of Thrones` com header "Accept-Language: en-US"
    Então o status é `200`
    E o body da resposta contém:
    """
    {"items": [{"overview": "<any-string>"}]}
    """

  # ── Verificação de idioma no Dashboard ─────────────────────────────────
  # O enrichment de séries passa pelo user-tracking, que propaga
  # Accept-Language para series-catalog. O overview no response vem no
  # idioma solicitado. O dashboard tem índice fixo porque só tem um item
  # (apenas Game of Thrones foi seedado como WANT_TO_WATCH).

  Cenário: Dashboard retorna overview em português com Accept-Language: pt-BR
    Dado que a série "Game of Thrones" existe no catálogo
    E que eu acompanho "Game of Thrones" como "WANT_TO_WATCH"
    Quando faço `GET /dashboard` com header "Accept-Language: pt-BR"
    Então o status é `200`
    E o campo `wantToWatch.items[0].overview` contém `Em uma terra onde os verões`

  Cenário: Dashboard retorna overview em inglês com Accept-Language: en-US
    Dado que a série "Game of Thrones" existe no catálogo
    E que eu acompanho "Game of Thrones" como "WANT_TO_WATCH"
    Quando faço `GET /dashboard` com header "Accept-Language: en-US"
    Então o status é `200`
    E o campo `wantToWatch.items[0].overview` contém `Seven noble families`

  # ── Verificação de tradução do reason na recomendação ──────────────────
  # O reason é gerado por template e traduzido via bundle i18n.

  Cenário: Recomendação retorna reason traduzido em pt-BR
    Dado que a série "O Ensaio" existe no catálogo
    E que eu acompanho "O Ensaio" como "WANT_TO_WATCH"
    Quando faço `GET /recommendation/next`
    Então o status é `200`
    E o campo `reason` contém `Quero Assistir`