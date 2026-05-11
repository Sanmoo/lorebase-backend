# language: pt

Funcionalidade: Busca de Séries
  Como usuário logado
  Quero buscar séries por título
  Para descobrir conteúdo novo

  Contexto:
    Dado que estou autenticado no sistema

  Cenário: Buscar série existente
    Dado que a série "O Ensaio" existe no catálogo
    E que uso o cabeçalho "Accept-Language: en-US"
    Quando faço `GET /series?q=O Ensaio`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "tmdbId": 46260,
          "title": "O Ensaio",
          "overview": "Brazilian comedy sketch series.",
          "seasonCount": 4,
          "genres": ["Comedy"]
        }
      ]
    }
    """

  Cenário: Ver detalhes de uma série
    Dado que a série "Game of Thrones" existe no catálogo
    E que uso o cabeçalho "Accept-Language: en-US"
    Quando faço `GET /series/1399`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "seriesId": "1399",
      "tmdbId": 1399,
      "title": "Game of Thrones",
      "overview": "<any-string>",
      "posterPath": "<any-string>",
      "seasonCount": 8,
      "genres": ["<any-string>"],
      "status": "<any-string>",
      "createdAt": "<any-string>"
    }
    """

  Cenário: Backfill de metadados da TMDB inclui novos campos
    Dado que a série "Stranger Things" existe no catálogo com metadados incompletos
    E o DynamoDB contém a série "66732" com metadados incompletos
    Quando faço `GET /series/66732`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "seriesId": "66732",
      "tmdbId": 66732,
      "title": "Stranger Things",
      "overview": "<any-string>",
      "posterPath": "<any-string>",
      "backdropPath": "<any-string>",
      "firstAirDate": "<any-string>",
      "genres": ["<any-string>"],
      "networks": ["<any-string>"],
      "seasonCount": 5,
      "voteAverage": "<any-number>",
      "voteCount": "<any-number>",
      "popularity": "<any-number>",
      "originCountry": ["<any-string>"],
      "episodeRunTime": ["<any-number>"],
      "numberOfEpisodes": "<any-number>",
      "createdBy": ["<any-string>"],
      "type": "<any-string>",
      "lastEpisodeToAir": {
        "airDate": "<any-string>",
        "episodeNumber": "<any-number>",
        "seasonNumber": "<any-number>",
        "name": "<any-string>",
        "overview": "<any-string>"
      },
      "nextEpisodeToAir": "<present>",
      "status": "<any-string>",
      "createdAt": "<any-string>"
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
          "title": "<any-string>",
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
      "title": "<any-string>",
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
        {"title": "<any-string>"}
      ]
    }
    """

  Cenário: Ver detalhes de uma série em português
    Dado que estou autenticado
    E que a série "Stranger Things" existe no catálogo
    E que uso o cabeçalho "Accept-Language: pt-BR"
    Quando faço `GET /series/66732`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "seriesId": "66732",
      "title": "Stranger Things",
      "overview": "<any-string>",
      "voteAverage": "<any-number>",
      "voteCount": "<any-number>",
      "popularity": "<any-number>",
      "originCountry": ["<any-string>"],
      "seasonCount": 5
    }
    """

  Cenário: Ver detalhes de uma série em inglês
    Dado que estou autenticado
    E que a série "Stranger Things" existe no catálogo
    E que uso o cabeçalho "Accept-Language: en-US"
    Quando faço `GET /series/66732`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "seriesId": "66732",
      "title": "Stranger Things",
      "overview": "<any-string>",
      "voteAverage": "<any-number>",
      "voteCount": "<any-number>",
      "popularity": "<any-number>",
      "originCountry": ["<any-string>"],
      "seasonCount": 5
    }
    """
