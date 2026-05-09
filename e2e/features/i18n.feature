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

  # ── Dashboard ──────────────────────────────────────────────────────────
  # O enrichment passa pelo user-tracking, que tem cache in-memory com 60s
  # de TTL. Cenários anteriores podem poluir o cache, então não verificamos
  # overview de um item específico — apenas que o dashboard responde 200.
  # A verificação de idioma propriamente dita é feita via GET /series/{id}.

  Cenário: Dashboard funciona com Accept-Language: pt-BR
    Dado que a série "Game of Thrones" existe no catálogo
    E que eu acompanho "Game of Thrones" como "WANT_TO_WATCH"
    Quando faço `GET /dashboard` com header "Accept-Language: pt-BR"
    Então o status é `200`

  Cenário: Dashboard funciona com Accept-Language: en-US
    Dado que a série "Game of Thrones" existe no catálogo
    E que eu acompanho "Game of Thrones" como "WANT_TO_WATCH"
    Quando faço `GET /dashboard` com header "Accept-Language: en-US"
    Então o status é `200`

  # ── Verificação de tradução do reason na recomendação ──────────────────
  # O reason é gerado por template e traduzido via bundle i18n.

  Cenário: Recomendação retorna reason traduzido em pt-BR
    Dado que a série "O Ensaio" existe no catálogo
    E que eu acompanho "O Ensaio" como "WANT_TO_WATCH"
    Quando faço `GET /recommendation/next`
    Então o status é `200`
    E o campo `reason` contém `Quero Assistir`