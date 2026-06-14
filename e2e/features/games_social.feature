# language: pt

Funcionalidade: Atividade Social de Jogos
  Como usuário logado
  Quero que minhas ações de tracking de jogos apareçam no feed social
  Para que amigos vejam o que estou jogando

  Contexto:
    Dado que estou autenticado no sistema
    E que o jogo "Hades" existe no catálogo

  Cenário: Evento "comecei a jogar" aparece na atividade
    Dado que eu acompanho "Hades" como "WANT_TO_PLAY" com mediaType "game"
    Quando faço `PUT /tracking/<seededGame:Hades>?mediaType=game`
    """
    {
      "status": "PLAYING"
    }
    """
    Então o status é `200`
    Quando consulto a atividade de <user>
    Então o status é `200`
    E o body da resposta contém um item com `"mediaType": "GAME"`
    E o body da resposta contém um item com `"activityType": "STARTED_PLAYING"`

  Cenário: Evento "concluí jogo" aparece na atividade
    Dado que eu acompanho "Hades" como "WANT_TO_PLAY" com mediaType "game"
    Quando faço `PUT /tracking/<seededGame:Hades>?mediaType=game`
    """
    {
      "status": "COMPLETED"
    }
    """
    Então o status é `200`
    Quando consulto a atividade de <user>
    Então o status é `200`
    E o body da resposta contém um item com `"mediaType": "GAME"`
    E o body da resposta contém um item com `"activityType": "COMPLETED"`

  Cenário: Evento "jogo adicionado à lista" aparece na atividade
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
    Quando consulto a atividade de <user>
    Então o status é `200`
    E o body da resposta contém um item com `"mediaType": "GAME"`
    E o body da resposta contém um item com `"activityType": "ADDED_TO_LIST"`
