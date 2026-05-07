# language: pt

Funcionalidade: Busca de Séries
  Como usuário logado
  Quero buscar séries por título
  Para descobrir conteúdo novo

  Contexto:
    Dado que estou autenticado no sistema

  Cenário: Buscar série existente
    Dado que a série "O Ensaio" existe no catálogo
    Quando faço `GET /series?q=O Ensaio`
    Então o status é `200`
    E o body da resposta é:
    """
    {
      "items": [
        {
          "title": "O Ensaio",
          "tmdbId": "<any-number>",
          "seasonCount": "<any-number>"
        }
      ],
      "count": 1
    }
    """

  Cenário: Ver detalhes de uma série
    Dado que a série "Game of Thrones" existe no catálogo
    Quando faço `GET /series/1399`
    Então o status é `200`
    E o body da resposta é:
    """
    {
      "seriesId": "1399",
      "title": "Game of Thrones",
      "overview": "<any-string>",
      "genres": ["Drama"],
      "seasonCount": 8
    }
    """

  Cenário: Buscar série desconhecida, ver detalhes e recuperar temporadas na busca
    Quando faço `GET /series?q=A dona da bola`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "title": "A dona da bola",
          "tmdbId": "<any-number>"
        }
      ]
    }
    """
    Quando obtenho o `tmdbId` do primeiro item como `seriesId`
    E faço `GET /series/<seriesId>`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "title": "A dona da bola",
      "seasonCount": "<any-number>"
    }
    """
    E o campo `seasonCount` é maior que `0`
    Quando faço `GET /series?q=A dona da bola`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {"title": "A dona da bola"}
      ]
    }
    """
