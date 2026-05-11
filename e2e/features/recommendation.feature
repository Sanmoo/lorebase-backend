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
    E que uso o cabeçalho "Accept-Language: en-US"
    Quando faço `GET /recommendation/next`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "seriesId": "<any-string>",
      "recommendedAt": "<any-string>",
      "reason": "<any-string>",
      "series": {
        "seriesId": "<any-string>",
        "tmdbId": "<any-number>",
        "title": "<any-string>",
        "overview": "<any-string>",
        "posterPath": "<any-string>",
        "genres": ["<any-string>"],
        "seasonCount": "<any-number>",
        "status": "<any-string>",
        "createdAt": "<any-string>"
      }
    }
    """
