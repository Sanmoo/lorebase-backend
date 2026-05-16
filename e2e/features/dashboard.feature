# language: pt

Funcionalidade: Dashboard
  Como usuário logado
  Quero ver um resumo do meu progresso
  Para acompanhar minhas séries

  Contexto:
    Dado que estou autenticado no sistema

  Cenário: Dashboard vazio
    Quando faço `GET /dashboard`
    Então o status é `200`
    E o body da resposta é:
    """
    {
      "watching":    {"items": [], "total": 0, "hasMore": false},
      "wantToWatch": {"items": [], "total": 0, "hasMore": false},
      "completed":   {"items": [], "total": 0, "hasMore": false},
      "dropped":     {"items": [], "total": 0, "hasMore": false},
      "stats": {
        "watchingCount": 0,
        "wantToWatchCount": 0,
        "completedCount": 0,
        "droppedCount": 0,
        "totalTracked": 0
      }
    }
    """

  Cenário: Dashboard com séries em diferentes status
    Dado que a série "Stranger Things" existe no catálogo
    E que a série "Breaking Bad" existe no catálogo
    E que eu acompanho "Stranger Things" como "WATCHING"
    E que eu acompanho "Breaking Bad" como "WANT_TO_WATCH"
    Quando faço `GET /dashboard`
    Então o status é `200`
    E o body da resposta é:
    """
    {
      "watching": {
        "items": [
          {
            "mediaId": "66732",
            "mediaType": "SERIES",
            "title": "<any-string>",
            "overview": "<any-string>",
            "posterPath": "<any-string>",
            "status": "WATCHING",
            "seasonCount": "<any-number>",
            "addedAt": "<any-string>"
          }
        ],
        "total": 1,
        "hasMore": false
      },
      "wantToWatch": {
        "items": [
          {
            "mediaId": "1396",
            "mediaType": "SERIES",
            "title": "<any-string>",
            "overview": "<any-string>",
            "posterPath": "<any-string>",
            "status": "WANT_TO_WATCH",
            "seasonCount": "<any-number>",
            "addedAt": "<any-string>"
          }
        ],
        "total": 1,
        "hasMore": false
      },
      "completed": {
        "items": [],
        "total": 0,
        "hasMore": false
      },
      "dropped": {
        "items": [],
        "total": 0,
        "hasMore": false
      },
      "stats": {
        "watchingCount": 1,
        "wantToWatchCount": 1,
        "completedCount": 0,
        "droppedCount": 0,
        "totalTracked": 2
      }
    }
    """

  Cenário: Stats refletem contagens corretas entre múltiplos status
    Dado que a série "Stranger Things" existe no catálogo
    E que a série "Breaking Bad" existe no catálogo
    E que a série "Game of Thrones" existe no catálogo
    E que a série "Naruto" existe no catálogo
    E que eu acompanho "Stranger Things" como "WATCHING"
    E que eu acompanho "Breaking Bad" como "WANT_TO_WATCH"
    E que eu acompanho "Game of Thrones" como "COMPLETED"
    E que eu acompanho "Naruto" como "DROPPED"
    Quando faço `GET /dashboard`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "stats": {
        "watchingCount": 1,
        "wantToWatchCount": 1,
        "completedCount": 1,
        "droppedCount": 1,
        "totalTracked": 4
      }
    }
    """

  Cenário: Página de dashboard exibe items por seção
    Dado que a série "Stranger Things" existe no catálogo
    E que a série "Breaking Bad" existe no catálogo
    E que a série "Game of Thrones" existe no catálogo
    E que a série "Naruto" existe no catálogo
    E que eu acompanho "Stranger Things" como "WATCHING"
    E que eu acompanho "Breaking Bad" como "WANT_TO_WATCH"
    E que eu acompanho "Game of Thrones" como "COMPLETED"
    E que eu acompanho "Naruto" como "DROPPED"
    Quando faço `GET /dashboard`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "watching": {
        "items": [
          {
            "mediaId": "66732",
            "mediaType": "SERIES",
            "title": "<any-string>",
            "overview": "<any-string>",
            "posterPath": "<any-string>",
            "status": "WATCHING",
            "seasonCount": "<any-number>",
            "addedAt": "<any-string>"
          }
        ],
        "total": 1,
        "hasMore": false
      },
      "wantToWatch": {
        "items": [
          {
            "mediaId": "1396",
            "mediaType": "SERIES",
            "title": "<any-string>",
            "overview": "<any-string>",
            "posterPath": "<any-string>",
            "status": "WANT_TO_WATCH",
            "seasonCount": "<any-number>",
            "addedAt": "<any-string>"
          }
        ],
        "total": 1,
        "hasMore": false
      },
      "completed": {
        "items": [
          {
            "mediaId": "1399",
            "mediaType": "SERIES",
            "title": "<any-string>",
            "overview": "<any-string>",
            "posterPath": "<any-string>",
            "status": "COMPLETED",
            "seasonCount": "<any-number>",
            "addedAt": "<any-string>"
          }
        ],
        "total": 1,
        "hasMore": false
      },
      "dropped": {
        "items": [
          {
            "mediaId": "46260",
            "mediaType": "SERIES",
            "title": "<any-string>",
            "overview": "<any-string>",
            "posterPath": "<any-string>",
            "status": "DROPPED",
            "seasonCount": "<any-number>",
            "addedAt": "<any-string>"
          }
        ],
        "total": 1,
        "hasMore": false
      }
    }
    """

  # ── Movie dashboard scenarios ─────────────────────────────────────────

  Cenário: Dashboard com filmes e séries misturados
    Dado que o filme "Inception" existe no catálogo
    E que a série "Naruto" existe no catálogo
    E que eu acompanho o filme "Inception" como "WANT_TO_WATCH"
    E que eu acompanho "Naruto" como "WATCHING"
    Quando faço `GET /dashboard`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "wantToWatch": {
        "items": [
          {
            "mediaId": "27205",
            "mediaType": "MOVIE",
            "title": "<any-string>",
            "overview": "<any-string>",
            "posterPath": "<any-string>",
            "runtime": "<any-number>",
            "status": "WANT_TO_WATCH",
            "addedAt": "<any-string>"
          }
        ],
        "total": 1,
        "hasMore": false
      },
      "watching": {
        "items": [
          {
            "mediaId": "46260",
            "mediaType": "SERIES",
            "title": "<any-string>",
            "overview": "<any-string>",
            "posterPath": "<any-string>",
            "status": "WATCHING",
            "seasonCount": "<any-number>",
            "addedAt": "<any-string>"
          }
        ],
        "total": 1,
        "hasMore": false
      },
      "stats": {
        "watchingCount": 1,
        "wantToWatchCount": 1,
        "completedCount": 0,
        "droppedCount": 0,
        "totalTracked": 2
      }
    }
    """

  Cenário: Dashboard filtrado por mediaType MOVIE
    Dado que o filme "Inception" existe no catálogo
    E que a série "Naruto" existe no catálogo
    E que eu acompanho o filme "Inception" como "WANT_TO_WATCH"
    E que eu acompanho "Naruto" como "WATCHING"
    Quando faço `GET /dashboard?mediaType=MOVIE`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "wantToWatch": {
        "items": [
          {
            "mediaId": "27205",
            "mediaType": "MOVIE",
            "title": "<any-string>",
            "overview": "<any-string>",
            "posterPath": "<any-string>",
            "runtime": "<any-number>",
            "status": "WANT_TO_WATCH",
            "addedAt": "<any-string>"
          }
        ],
        "total": 1,
        "hasMore": false
      },
      "watching": {
        "items": [],
        "total": 0,
        "hasMore": false
      },
      "stats": {
        "watchingCount": 0,
        "wantToWatchCount": 1,
        "completedCount": 0,
        "droppedCount": 0,
        "totalTracked": 1
      }
    }
    """
