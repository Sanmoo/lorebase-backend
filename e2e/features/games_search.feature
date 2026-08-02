# language: pt

Funcionalidade: Busca de Jogos via BFF
  Como usuário logado
  Quero procurar jogos no catálogo
  Para encontrar novos jogos para acompanhar

  Contexto:
    Dado que estou autenticado no sistema
    E que o jogo "The Legend of Zelda: Breath of the Wild" existe no catálogo
    E que o jogo "Hades" existe no catálogo
    E que o jogo "Stardew Valley" existe no catálogo

  Cenário: Buscar jogos por query
    Quando faço `GET /games?q=Had&page=1&limit=20`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "query": "Had"
    }
    """
    E o body da resposta contém um item com `"title": "Hades"`

  Cenário: Detalhe de jogo por ID
    Quando faço `GET /games/<seededGame:Hades>`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "gameId": "<seededGame:Hades>",
      "title": "Hades"
    }
    """
    E o campo `platforms` contém `Switch`

  Cenário: Busca sem query retorna 400
    Quando faço `GET /games`
    Então o status é `400`

  Cenário: Detalhe de jogo inexistente retorna 404
    # NB: 99999 is a real IGDB game ("Draw A Stickman: Episode 2"); the
    # catalog falls back to IGDB on cache miss, so a non-seeded id that
    # exists upstream must return 200. Use an id far beyond IGDB's id
    # space so the provider answers empty (→ 404).
    Quando faço `GET /games/999999999`
    Então o status é `404`
