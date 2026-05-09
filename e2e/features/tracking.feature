# language: pt

Funcionalidade: Gerenciamento de Tracking
  Como usuário logado
  Quero registrar e gerenciar séries que acompanho
  Para controlar meu progresso

  Contexto:
    Dado que estou autenticado no sistema

  Cenário: Adicionar série como "quero assistir"
    Dado que a série "O Ensaio" existe no catálogo
    Quando faço `POST /tracking`
    """
    {
      "seriesId": "46260",
      "status": "WANT_TO_WATCH"
    }
    """
    Então o status é `201`
    E o body da resposta é:
    """
    {
      "trackingId": "<any-string>",
      "userId": "<any-string>",
      "seriesId": "46260",
      "status": "WANT_TO_WATCH",
      "addedAt": "<any-string>",
      "lastUpdated": "<any-string>"
    }
    """

  Cenário: Atualizar status e avaliar série
    Dado que a série "O Ensaio" existe no catálogo
    E que eu acompanho "O Ensaio" como "WANT_TO_WATCH"
    Quando faço `PUT /tracking/46260`
    """
    {
      "status": "COMPLETED",
      "seriesRating": 8
    }
    """
    Então o status é `200`
    E o body da resposta é:
    """
    {
      "trackingId": "<any-string>",
      "userId": "<any-string>",
      "seriesId": "46260",
      "status": "COMPLETED",
      "seriesRating": 8,
      "addedAt": "<any-string>",
      "lastUpdated": "<any-string>"
    }
    """
    Quando faço `PUT /tracking/46260`
    """
    {
      "seasonRatings": [
        {"seasonNumber": 1, "rating": 7},
        {"seasonNumber": 2, "rating": 8},
        {"seasonNumber": 3, "rating": 9}
      ]
    }
    """
    Então o status é `200`
    E o body da resposta é:
    """
    {
      "trackingId": "<any-string>",
      "userId": "<any-string>",
      "seriesId": "46260",
      "status": "COMPLETED",
      "seriesRating": 8,
      "seasonRatings": [
        {
          "seasonNumber": 1,
          "rating": 7,
          "ratedAt": "<any-string>"
        },
        {
          "seasonNumber": 2,
          "rating": 8,
          "ratedAt": "<any-string>"
        },
        {
          "seasonNumber": 3,
          "rating": 9,
          "ratedAt": "<any-string>"
        }
      ],
      "addedAt": "<any-string>",
      "lastUpdated": "<any-string>"
    }
    """

  Cenário: Listar tracking por status
    Dado que a série "O Ensaio" existe no catálogo
    E que a série "Stranger Things" existe no catálogo
    E que eu acompanho "O Ensaio" como "COMPLETED"
    E que eu acompanho "Stranger Things" como "WANT_TO_WATCH"
    Quando faço `GET /tracking?status=COMPLETED`
    Então o status é `200`
    E o body da resposta é:
    """
    {
      "items": [
        {
          "trackingId": "<any-string>",
          "userId": "<any-string>",
          "seriesId": "46260",
          "status": "COMPLETED",
          "addedAt": "<any-string>",
          "lastUpdated": "<any-string>"
        }
      ],
      "totalCount": 1,
      "page": 1,
      "pageSize": 10
    }
    """

  Cenário: Listar tracking com enriquecimento de séries
    Dado que a série "O Ensaio" existe no catálogo
    E que a série "Stranger Things" existe no catálogo
    E que eu acompanho "O Ensaio" como "WANT_TO_WATCH"
    E que eu acompanho "Stranger Things" como "WATCHING"
    Quando faço `GET /tracking?includeSeries=true`
    Então o status é `200`
    E o body da resposta é:
    """
    {
      "items": [
        {
          "trackingId": "<any-string>",
          "userId": "<any-string>",
          "seriesId": "46260",
          "status": "WANT_TO_WATCH",
          "series": {
            "tmdbId": 46260,
            "title": "O Ensaio",
            "overview": "Brazilian comedy sketch series.",
            "posterPath": "https://image.tmdb.org/t/p/w500/8gP1g7fGysWfQqHZFQjBg8F6ys.jpg",
            "genres": ["Comedy"],
            "seasonCount": 4,
            "status": "Ended"
          },
          "addedAt": "<any-string>",
          "lastUpdated": "<any-string>"
        },
        {
          "trackingId": "<any-string>",
          "userId": "<any-string>",
          "seriesId": "66732",
          "status": "WATCHING",
          "series": {
            "tmdbId": 66732,
            "title": "Stranger Things",
            "overview": "When a young boy vanishes, a small town uncovers a mystery.",
            "posterPath": "https://image.tmdb.org/t/p/w500/49WJNfFA0L5V6jB3qMZ5P1M1Zz.jpg",
            "genres": ["Drama"],
            "seasonCount": 5,
            "status": "Returning Series"
          },
          "addedAt": "<any-string>",
          "lastUpdated": "<any-string>"
        }
      ],
      "totalCount": 2,
      "page": 1,
      "pageSize": 10
    }
    """

  Cenário: Listar tracking com pageSize personalizado
    Dado que a série "O Ensaio" existe no catálogo
    E que a série "Stranger Things" existe no catálogo
    E que a série "Game of Thrones" existe no catálogo
    E que eu acompanho "O Ensaio" como "WANT_TO_WATCH"
    E que eu acompanho "Stranger Things" como "WATCHING"
    E que eu acompanho "Game of Thrones" como "COMPLETED"
    Quando faço `GET /tracking?pageSize=2`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {"seriesId": "<any-string>", "status": "<any-string>"},
        {"seriesId": "<any-string>", "status": "<any-string>"}
      ],
      "totalCount": 3,
      "pageSize": 2
    }
    """
