# language: pt

Funcionalidade: Internacionalização
  Como usuário logado
  Quero receber resultados no meu idioma
  Para ter uma experiência localizada

  Contexto:
    Dado que estou autenticado no sistema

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

  Cenário: Recomendação retorna reason traduzido em pt-BR
    Dado que a série "O Ensaio" existe no catálogo
    E que eu acompanho "O Ensaio" como "WANT_TO_WATCH"
    Quando faço `GET /recommendation/next`
    Então o status é `200`
    E o campo `reason` contém `Quero Assistir`

  # Search: o BFF propaga Accept-Language para series-catalog, que usa o locale
  # nas queries ao TMDB. O overview do primeiro resultado deve vir no idioma solicitado.

  Cenário: Busca retorna overview em português com Accept-Language: pt-BR
    Quando faço `GET /series?q=Game of Thrones` com header "Accept-Language: pt-BR"
    Então o status é `200`
    E o campo `items[0].overview` contém `Em uma terra onde os verões`

  Cenário: Busca retorna overview em inglês com Accept-Language: en-US
    Quando faço `GET /series?q=Game of Thrones` com header "Accept-Language: en-US"
    Então o status é `200`
    E o campo `items[0].overview` contém `Seven noble families`

  # Dashboard: não cobre i18n porque user-tracking (responsável pelo enrichment de
  # séries no dashboard) não propaga Accept-Language para series-catalog. O
  # enrichment sempre usa locale default (pt-BR). Se no futuro o user-tracking
  # passar a propagar locale, adicionar cenários aqui.
