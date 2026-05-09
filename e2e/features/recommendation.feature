# language: pt

Funcionalidade: Recomendações
  Como usuário logado
  Quero receber recomendações personalizadas
  Para descobrir o que assistir

  Contexto:
    Dado que estou autenticado no sistema

  Cenário: Recomendação sem tracking
    Quando faço `GET /recommendation/next`
    Então o status é `404`

  Cenário: Recomendação com séries na lista
    Dado que a série "O Ensaio" existe no catálogo
    E que eu acompanho "O Ensaio" como "WANT_TO_WATCH"
    Quando faço `GET /recommendation/next`
    Então o status é `200`
    E o body da resposta é:
    """
    {
      "seriesId": "46260",
      "recommendedAt": "<any-string>",
      "reason": "<any-string>",
      "series": {
        "seriesId": "46260",
        "tmdbId": 46260,
        "title": "O Ensaio",
        "overview": "Brazilian comedy sketch series.",
        "posterPath": "https://image.tmdb.org/t/p/w500/8gP1g7fGysWfQqHZFQjBg8F6ys.jpg",
        "genres": ["Comedy"],
        "seasonCount": 4,
        "status": "Ended",
        "createdAt": "<any-string>"
      }
    }
    """
