# language: pt

Funcionalidade: Gerenciamento de Tracking
  Como usuário logado
  Quero registrar e gerenciar séries que acompanho
  Para controlar meu progresso

  Contexto:
    Dado que estou autenticado no sistema

  Cenário: Adicionar série como "quero assistir"
    Dado que a série "Naruto" existe no catálogo
    Quando faço `POST /tracking`
    """
    {
      "mediaId": "46260",
      "mediaType": "SERIES",
      "status": "WANT_TO_WATCH"
    }
    """
    Então o status é `201`
    E o body da resposta é:
    """
    {
      "trackingId": "<any-string>",
      "userId": "<any-string>",
      "mediaId": "46260",
      "mediaType": "SERIES",
      "status": "WANT_TO_WATCH",
      "addedAt": "<any-string>",
      "lastUpdated": "<any-string>"
    }
    """

  Cenário: Adicionar série com nota e review em uma única requisição
    Dado que a série "Naruto" existe no catálogo
    Quando faço `POST /tracking`
    """
    {
      "mediaId": "46260",
      "mediaType": "SERIES",
      "status": "WANT_TO_WATCH",
      "seriesRating": 8,
      "seriesReview": "Ótima obra."
    }
    """
    Então o status é `201`
    E o body da resposta contém:
    """
    {
      "mediaId": "46260",
      "mediaType": "SERIES",
      "status": "WANT_TO_WATCH",
      "rating": 8,
      "review": "Ótima obra."
    }
    """

  Cenário: Atualizar status e avaliar série
    Dado que a série "Naruto" existe no catálogo
    E que eu acompanho "Naruto" como "WANT_TO_WATCH"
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
      "mediaId": "46260",
      "mediaType": "SERIES",
      "status": "COMPLETED",
      "rating": 8,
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
      "mediaId": "46260",
      "mediaType": "SERIES",
      "status": "COMPLETED",
      "rating": 8,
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

  Cenário: Alterar nota de série já avaliada
    Dado que a série "Naruto" existe no catálogo
    E que eu acompanho "Naruto" como "COMPLETED"
    Quando faço `PUT /tracking/46260`
    """
    {
      "seriesRating": 7
    }
    """
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "mediaId": "46260",
      "rating": 7
    }
    """
    Quando faço `PUT /tracking/46260`
    """
    {
      "seriesRating": 9
    }
    """
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "mediaId": "46260",
      "rating": 9
    }
    """

  Cenário: Consultar tracking direto por mídia acompanhada
    Dado que a série "Naruto" existe no catálogo
    E que eu acompanho "Naruto" como "WANT_TO_WATCH"
    Quando faço `GET /tracking/46260?mediaType=series`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "mediaId": "46260",
      "mediaType": "SERIES",
      "status": "WANT_TO_WATCH"
    }
    """

  Cenário: Consultar tracking direto com mediaType divergente
    Dado que a série "Naruto" existe no catálogo
    E que eu acompanho "Naruto" como "WANT_TO_WATCH"
    Quando faço `GET /tracking/46260?mediaType=movie`
    Então o status é `404`

  Cenário: Listar tracking por status
    Dado que a série "Naruto" existe no catálogo
    E que a série "Stranger Things" existe no catálogo
    E que eu acompanho "Naruto" como "COMPLETED"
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
          "mediaId": "46260",
          "mediaType": "SERIES",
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
    Dado que a série "Naruto" existe no catálogo
    E que a série "Stranger Things" existe no catálogo
    E que eu acompanho "Naruto" como "WANT_TO_WATCH"
    E que eu acompanho "Stranger Things" como "WATCHING"
    E que uso o cabeçalho "Accept-Language: en-US"
    Quando faço `GET /tracking?includeMedia=true`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "trackingId": "<any-string>",
          "userId": "<any-string>",
          "mediaId": "<any-string>",
          "mediaType": "SERIES",
          "status": "<any-string>",
          "media": {
            "tmdbId": "<any-number>",
            "title": "<any-string>",
            "overview": "<any-string>",
            "posterPath": "<any-string>",
            "genres": ["<any-string>"],
            "seasonCount": "<any-number>",
            "status": "<any-string>"
          },
          "addedAt": "<any-string>",
          "lastUpdated": "<any-string>"
        },
        {
          "trackingId": "<any-string>",
          "userId": "<any-string>",
          "mediaId": "<any-string>",
          "status": "<any-string>",
          "media": {
            "tmdbId": "<any-number>",
            "title": "<any-string>",
            "overview": "<any-string>",
            "posterPath": "<any-string>",
            "genres": ["<any-string>"],
            "seasonCount": "<any-number>",
            "status": "<any-string>"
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
    Dado que a série "Naruto" existe no catálogo
    E que a série "Stranger Things" existe no catálogo
    E que a série "Game of Thrones" existe no catálogo
    E que eu acompanho "Naruto" como "WANT_TO_WATCH"
    E que eu acompanho "Stranger Things" como "WATCHING"
    E que eu acompanho "Game of Thrones" como "COMPLETED"
    Quando faço `GET /tracking?pageSize=2`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {"mediaId": "<any-string>", "mediaType": "SERIES", "status": "<any-string>"},
        {"mediaId": "<any-string>", "mediaType": "SERIES", "status": "<any-string>"}
      ],
      "totalCount": 3,
      "pageSize": 2
    }
    """

  # ── Movie tracking scenarios ─────────────────────────────────────────

  Cenário: Adicionar filme como "quero assistir"
    Dado que o filme "Inception" existe no catálogo
    Quando faço `POST /tracking`
    """
    {
      "mediaId": "27205",
      "mediaType": "MOVIE",
      "status": "WANT_TO_WATCH"
    }
    """
    Então o status é `201`
    E o body da resposta contém:
    """
    {
      "mediaId": "27205",
      "mediaType": "MOVIE",
      "status": "WANT_TO_WATCH"
    }
    """

  Cenário: Atualizar status de filme acompanhado
    Dado que o filme "Inception" existe no catálogo
    E que eu acompanho o filme "Inception" como "WANT_TO_WATCH"
    Quando faço `PUT /tracking/27205`
    """
    {
      "status": "COMPLETED",
      "seriesRating": 5
    }
    """
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "mediaId": "27205",
      "mediaType": "MOVIE",
      "status": "COMPLETED",
      "rating": 5
    }
    """

  Cenário: Listar tracking por mediaType
    Dado que o filme "The Matrix" existe no catálogo
    E que a série "Naruto" existe no catálogo
    E que eu acompanho o filme "The Matrix" como "COMPLETED"
    E que eu acompanho "Naruto" como "WANT_TO_WATCH"
    Quando faço `GET /tracking?mediaType=MOVIE`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "mediaId": "603",
          "mediaType": "MOVIE",
          "status": "COMPLETED"
        }
      ],
      "totalCount": 1
    }
    """

  # ── Movie tracking scenarios ─────────────────────────────────────────

  Cenário: Adicionar filme como "quero assistir"
    Dado que o filme "Inception" existe no catálogo
    Quando faço `POST /tracking`
    """
    {
      "mediaId": "27205",
      "mediaType": "MOVIE",
      "status": "WANT_TO_WATCH"
    }
    """
    Então o status é `201`
    E o body da resposta contém:
    """
    {
      "mediaId": "27205",
      "mediaType": "MOVIE",
      "status": "WANT_TO_WATCH"
    }
    """

  Cenário: Atualizar status de filme acompanhado
    Dado que o filme "Inception" existe no catálogo
    E que eu acompanho o filme "Inception" como "WANT_TO_WATCH"
    Quando faço `PUT /tracking/27205`
    """
    {
      "status": "COMPLETED",
      "seriesRating": 5
    }
    """
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "mediaId": "27205",
      "mediaType": "MOVIE",
      "status": "COMPLETED",
      "rating": 5
    }
    """

  Cenário: Listar tracking por mediaType
    Dado que o filme "The Matrix" existe no catálogo
    E que a série "Naruto" existe no catálogo
    E que eu acompanho o filme "The Matrix" como "COMPLETED"
    E que eu acompanho "Naruto" como "WANT_TO_WATCH"
    Quando faço `GET /tracking?mediaType=MOVIE`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "mediaId": "603",
          "mediaType": "MOVIE",
          "status": "COMPLETED"
        }
      ],
      "totalCount": 1
    }
    """
