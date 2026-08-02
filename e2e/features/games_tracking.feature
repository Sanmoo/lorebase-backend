# language: pt

Funcionalidade: Gerenciamento de Tracking de Jogos
  Como usuário logado
  Quero registrar e gerenciar jogos que acompanho
  Para controlar meu progresso de jogatina

  Contexto:
    Dado que estou autenticado no sistema
    E que o jogo "The Legend of Zelda: Breath of the Wild" existe no catálogo
    E que o jogo "Hades" existe no catálogo
    E que o jogo "Stardew Valley" existe no catálogo

  Cenário: Adicionar jogo como "quero jogar"
    Quando faço `POST /tracking`
    """
    {
      "mediaId": "<seededGame:Hades>",
      "mediaType": "game",
      "status": "WANT_TO_PLAY",
      "selectedPlatform": "Switch"
    }
    """
    Então o status é `201`
    E o body da resposta contém:
    """
    {
      "mediaType": "GAME",
      "selectedPlatform": "Switch"
    }
    """

  Cenário: Rejeitar status "quero assistir" para jogo
    Quando faço `POST /tracking`
    """
    {
      "mediaId": "<seededGame:Hades>",
      "mediaType": "game",
      "status": "WANT_TO_WATCH"
    }
    """
    Então o status é `400`

  Cenário: Atualizar horas jogadas e avaliar jogo
    Dado que eu acompanho "Hades" como "WANT_TO_PLAY" com mediaType "game"
    Quando faço `PUT /tracking/<seededGame:Hades>?mediaType=game`
    """
    {
      "status": "PLAYING",
      "rating": 9,
      "review": "Combate fluido e história envolvente.",
      "hoursPlayed": 42.5
    }
    """
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "mediaType": "GAME",
      "status": "PLAYING",
      "hoursPlayed": 42.5
    }
    """

  Cenário: Adicionar jogo com nota, review e horas em uma única requisição
    Quando faço `POST /tracking`
    """
    {
      "mediaId": "<seededGame:Hades>",
      "mediaType": "game",
      "status": "WANT_TO_PLAY",
      "selectedPlatform": "Switch",
      "hoursPlayed": 12.5,
      "rating": 9,
      "review": "Combate fluido e história envolvente."
    }
    """
    Então o status é `201`
    E o body da resposta contém:
    """
    {
      "mediaType": "GAME",
      "status": "WANT_TO_PLAY",
      "selectedPlatform": "Switch",
      "hoursPlayed": 12.5,
      "rating": 9,
      "review": "Combate fluido e história envolvente."
    }
    """
    Quando faço `GET /tracking/<seededGame:Hades>?mediaType=game`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "mediaType": "GAME",
      "hoursPlayed": 12.5,
      "rating": 9,
      "review": "Combate fluido e história envolvente."
    }
    """

  Cenário: Rejeitar nota inválida no create
    Quando faço `POST /tracking`
    """
    {
      "mediaId": "<seededGame:Hades>",
      "mediaType": "game",
      "status": "WANT_TO_PLAY",
      "rating": 11
    }
    """
    Então o status é `400`

  Cenário: Atualizar plataforma escolhida
    Dado que eu acompanho "Hades" como "WANT_TO_PLAY" com mediaType "game"
    Quando faço `PUT /tracking/<seededGame:Hades>?mediaType=game`
    """
    {
      "selectedPlatform": "PS5"
    }
    """
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "selectedPlatform": "PS5"
    }
    """

  Cenário: Rejeitar horas negativas
    Dado que eu acompanho "Hades" como "WANT_TO_PLAY" com mediaType "game"
    Quando faço `PUT /tracking/<seededGame:Hades>?mediaType=game`
    """
    {
      "hoursPlayed": -1
    }
    """
    Então o status é `400`

  Cenário: Consultar tracking de jogo por mediaType
    Dado que eu acompanho "Hades" como "WANT_TO_PLAY" com mediaType "game"
    Quando faço `GET /tracking/<seededGame:Hades>?mediaType=game`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "mediaType": "GAME",
      "status": "WANT_TO_PLAY"
    }
    """

  Cenário: Rejeitar consulta com mediaType divergente
    Dado que eu acompanho "Hades" como "WANT_TO_PLAY" com mediaType "game"
    Quando faço `GET /tracking/<seededGame:Hades>?mediaType=series`
    Então o status é `404`

  Cenário: Deletar tracking de jogo via mediaType query
    Dado que eu acompanho "Hades" como "WANT_TO_PLAY" com mediaType "game"
    Quando faço `DELETE /tracking/<seededGame:Hades>?mediaType=game`
    Então o status é `204`

  Cenário: Listar tracking de jogos por mediaType
    Dado que eu acompanho "Hades" como "WANT_TO_PLAY" com mediaType "game"
    E que eu acompanho "The Legend of Zelda: Breath of the Wild" como "PLAYING" com mediaType "game"
    Quando faço `GET /tracking?mediaType=game`
    Então o status é `200`
    E o body da resposta contém 2 itens
    E cada item do body da resposta tem `"mediaType": "GAME"`

  Cenário: Rejeitar status inválido para jogo em listagem
    Quando faço `GET /tracking?mediaType=game&status=WANT_TO_WATCH`
    Então o status é `400`

  Cenário: Dashboard de games com status mapeados
    Dado que eu acompanho "Hades" como "WANT_TO_PLAY" com mediaType "game"
    E que eu acompanho "The Legend of Zelda: Breath of the Wild" como "PLAYING" com mediaType "game"
    Quando faço `GET /dashboard?mediaType=game`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "stats": {
        "wantToWatchCount": 1,
        "watchingCount": 1
      }
    }
    """

  Cenário: Listar tracking de jogos por status
    Dado que eu acompanho "Hades" como "WANT_TO_PLAY" com mediaType "game"
    E que eu acompanho "The Legend of Zelda: Breath of the Wild" como "PLAYING" com mediaType "game"
    E que eu acompanho "Stardew Valley" como "PLAYING" com mediaType "game"
    Quando faço `GET /tracking?mediaType=game&status=PLAYING`
    Então o status é `200`
    E o body da resposta contém 2 itens
    E cada item do body da resposta tem `"mediaType": "GAME"`
    E cada item do body da resposta tem `"status": "PLAYING"`
