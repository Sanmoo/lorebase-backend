# language: pt

Funcionalidade: Social Features
  Como usuário logado
  Quero interagir com perfis, seguir usuários e ver atividades
  Para descobrir conteúdo através de conexões sociais

  Contexto:
    Dado que estou autenticado no sistema
    E que o contexto social está limpo para o usuário atual

  Cenário: Criar e consultar próprio perfil
    Quando faço `PUT /users/me/profile`
    """
    {
      "displayName": "Fulano de Tal",
      "avatarUrl": "https://example.com/avatar.jpg",
      "isPublic": true
    }
    """
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "displayName": "Fulano de Tal",
      "isPublic": true
    }
    """
    Quando faço `GET /users/me/profile`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "displayName": "Fulano de Tal",
      "followingCount": 0,
      "followerCount": 0
    }
    """

  @aws-only
  Cenário: Atualizar avatar com upload de imagem
    Quando faço upload de um avatar PNG válido
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "avatarUrl": "<any-string>"
    }
    """
    E o avatarUrl da resposta é salvo como `avatarUrl`
    Quando faço `GET /users/me/profile`
    Então o status é `200`
    E o avatarUrl da resposta é igual a `avatarUrl`

  Cenário: Seguir e deixar de seguir
    Dado que estou autenticado como segundo usuário
    E que o segundo usuário atualiza seu perfil como público
    Quando faço `POST /users/<second_user_id>/follow`
    Então o status é `201`
    Quando faço `GET /users/me/following`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {"userId": "<second_user_id>"}
      ]
    }
    """
    Quando faço `DELETE /users/<second_user_id>/follow`
    Então o status é `204`
    Quando faço `GET /users/me/following`
    Então o body da resposta contém:
    """
    {
      "items": []
    }
    """

  Cenário: Perfil social expõe relação direcional entre viewer e perfil visitado
    Quando faço `PUT /users/me/profile`
    """
    {
      "displayName": "Usuário Principal",
      "isPublic": true
    }
    """
    Então o status é `200`
    Dado que estou autenticado como segundo usuário
    E que o segundo usuário atualiza seu perfil como público
    E que eu sigo o segundo usuário
    Quando faço `GET /users/<second_user_id>/profile`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "isFollowedByMe": true,
      "followsMe": false
    }
    """
    E o body da resposta não contém o campo `isFollowing`
    Quando o segundo usuário faz `GET /users/<primary_user_id>/profile`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "isFollowedByMe": false,
      "followsMe": true
    }
    """
    E o body da resposta não contém o campo `isFollowing`

  Cenário: Seguir usuário já seguido retorna conflito
    Dado que estou autenticado como segundo usuário
    E que o segundo usuário atualiza seu perfil como público
    E que eu sigo o segundo usuário
    Quando faço `POST /users/<second_user_id>/follow`
    Então o status é `409`

  Cenário: Não é possível seguir perfil privado
    Dado que estou autenticado como segundo usuário
    E que o segundo usuário atualiza seu perfil como privado
    Quando faço `POST /users/<second_user_id>/follow`
    Então o status é `404`

  Cenário: Outro usuário não pode ver perfil privado
    Dado que atualizo meu perfil como privado
    E que estou autenticado como segundo usuário
    Quando o segundo usuário tenta ver meu perfil
    Então o status é `404`

  Cenário: Atividade pública do perfil retorna mídia enriquecida e paginação
    Dado que estou autenticado como segundo usuário
    E que o segundo usuário atualiza seu perfil como público
    E que o segundo usuário tem atividades suficientes para paginar
    Quando faço `GET /profiles/<second_user_id>/activity?limit=1`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "eventId": "<any-string>",
          "userId": "<any-string>",
          "mediaType": "SERIES",
          "mediaPosterUrl": "<any-string>",
          "createdAt": "<any-string>"
        }
      ],
      "nextCursor": "<any-string>",
      "hasMore": true
    }
    """
    E obtenho o campo `nextCursor` como `activityCursor`
    Quando faço `GET /profiles/<second_user_id>/activity?limit=1&cursor=<activityCursor>`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "eventId": "<any-string>",
          "userId": "<any-string>",
          "mediaType": "SERIES",
          "mediaPosterUrl": "<any-string>",
          "createdAt": "<any-string>"
        }
      ],
      "nextCursor": "",
      "hasMore": false
    }
    """

  Cenário: Atividade de perfil privado retorna 404 para outro usuário
    Dado que estou autenticado como segundo usuário
    E que o segundo usuário atualiza seu perfil como privado
    E que o segundo usuário tem uma atividade "RATED" da série "Naruto" com nota 8
    Quando faço `GET /profiles/<second_user_id>/activity?limit=20`
    Então o status é `404`

  Cenário: Listas públicas do perfil retornam todos os status e filtros
    Dado que estou autenticado como segundo usuário
    E que o segundo usuário atualiza seu perfil como público
    E que o segundo usuário tem listas públicas com todos os status
    Quando faço `GET /profiles/<second_user_id>/lists?limit=20`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {"mediaType": "SERIES", "status": "WATCHING"},
        {"mediaType": "SERIES", "status": "COMPLETED"},
        {"mediaType": "SERIES", "status": "PLAN_TO_WATCH"},
        {"mediaType": "MOVIE", "status": "DROPPED"}
      ],
      "nextCursor": "<present>",
      "hasMore": false
    }
    """
    Quando faço `GET /profiles/<second_user_id>/lists?status=PLAN_TO_WATCH&mediaType=SERIES&limit=20`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "mediaId": "66732",
          "mediaType": "SERIES",
          "status": "PLAN_TO_WATCH",
          "title": "Stranger Things",
          "posterUrl": "<any-string>"
        }
      ],
      "nextCursor": "<present>",
      "hasMore": false
    }
    """

  Cenário: Listas de perfil privado retornam 404 para outro usuário
    Dado que atualizo meu perfil como privado
    E que estou autenticado como segundo usuário
    Quando o segundo usuário faz `GET /profiles/<primary_user_id>/lists?limit=20`
    Então o status é `404`

  Cenário: Afinidade pública do perfil retorna gêneros e mídias comuns
    Dado que estou autenticado como segundo usuário
    E que o segundo usuário atualiza seu perfil como público
    E que a série "Naruto" existe no catálogo
    E que eu acompanho "Naruto" como "COMPLETED"
    E que o segundo usuário também acompanha "Naruto" como "COMPLETED"
    Quando faço `GET /profiles/<second_user_id>/affinity`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "userId": "<any-string>",
      "affinityScore": "<any-number>",
      "commonGenres": ["Other"],
      "commonMediaIds": ["46260"],
      "commonMedia": [
        {
          "mediaId": "46260",
          "mediaType": "SERIES",
          "title": "Naruto",
          "posterUrl": "<any-string>"
        }
      ]
    }
    """

  Cenário: Evento de mídia adicionada à lista expõe nome da lista no perfil e feed
    Dado que estou autenticado como segundo usuário
    E que o segundo usuário atualiza seu perfil como público
    E que o contexto social está limpo para o usuário atual
    E que eu sigo o segundo usuário
    E que o segundo usuário também acompanha "Naruto" como "WANT_TO_WATCH"
    E a atividade pública do segundo usuário contém "ADDED_TO_LIST" da série "Naruto" com status "WANT_TO_WATCH" e listName "Quero assistir"
    Quando faço `GET /profiles/<second_user_id>/activity?limit=20`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "activityType": "ADDED_TO_LIST",
          "mediaTitle": "Naruto",
          "metadata": {
            "status": "WANT_TO_WATCH",
            "listName": "Quero assistir"
          }
        }
      ]
    }
    """
    Quando faço `GET /feed?limit=20`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "activityType": "ADDED_TO_LIST",
          "media": {
            "title": "Naruto"
          },
          "metadata": {
            "status": "WANT_TO_WATCH",
            "listName": "Quero assistir"
          }
        }
      ]
    }
    """

  Cenário: Feed mostra atividades enriquecidas de usuários seguidos com paginação
    Dado que estou autenticado como segundo usuário
    E que o segundo usuário atualiza seu perfil como público
    E que eu sigo o segundo usuário
    E que o segundo usuário tem atividades suficientes para paginar
    Quando faço `GET /feed?limit=1`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "user": {
            "userId": "<any-string>",
            "displayName": "Segundo Usuário",
            "avatarUrl": "<present>"
          },
          "media": {
            "mediaType": "SERIES",
            "posterUrl": "<any-string>"
          }
        }
      ],
      "nextCursor": "<any-string>",
      "hasMore": true
    }
    """
    E obtenho o campo `nextCursor` como `feedCursor`
    Quando faço `GET /feed?limit=1&cursor=<feedCursor>`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "user": {
            "userId": "<any-string>"
          },
          "media": {
            "mediaType": "SERIES"
          }
        }
      ],
      "nextCursor": "",
      "hasMore": false
    }
    """

  Cenário: Discovery retorna usuários com afinidade e mídias enriquecidas com paginação
    Dado que estou autenticado como segundo usuário
    E que o segundo usuário atualiza seu perfil como público
    E que a série "Naruto" existe no catálogo
    E que eu acompanho "Naruto" como "COMPLETED"
    E que o segundo usuário também acompanha "Naruto" como "COMPLETED"
    E que eu sigo o segundo usuário
    E que existem candidatos públicos suficientes para paginar no discovery
    Quando faço `GET /discover?limit=1`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "userId": "<any-string>",
          "displayName": "<any-string>",
          "affinityScore": "<any-number>",
          "commonMediaIds": ["46260"],
          "commonMedia": [
            {
              "mediaId": "46260",
              "mediaType": "SERIES",
              "title": "Naruto",
              "posterUrl": "<any-string>"
            }
          ],
          "isFollowedByMe": false
        }
      ],
      "nextCursor": "<any-string>",
      "hasMore": true
    }
    """
    E obtenho o campo `nextCursor` como `discoverCursor`
    Quando faço `GET /discover?limit=1&cursor=<discoverCursor>`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "userId": "<any-string>",
          "commonMediaIds": ["46260"],
          "commonMedia": [
            {
              "mediaId": "46260",
              "mediaType": "SERIES"
            }
          ]
        }
      ],
      "nextCursor": "",
      "hasMore": false
    }
    """
  Cenário: Seguindo retorna perfis públicos enriquecidos com paginação por cursor
    Dado que estou autenticado como segundo usuário
    E que o segundo usuário atualiza seu perfil como público
    E que eu sigo usuários públicos suficientes para paginar
    Quando faço `GET /users/me/following?limit=1`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "userId": "<any-string>",
          "displayName": "<any-string>",
          "avatarUrl": "<any-string>",
          "isFollowing": true
        }
      ],
      "nextCursor": "<any-string>",
      "hasMore": true,
      "limit": 1
    }
    """
    E obtenho o `userId` do primeiro item como `firstFollowingUserId`
    E obtenho o campo `nextCursor` como `followingCursor`
    Quando faço `GET /users/me/following?limit=1&cursor=<followingCursor>`
    Então o status é `200`
    E o primeiro item não tem `userId` igual a `firstFollowingUserId`

  Cenário: Seguidores retornam perfis públicos enriquecidos
    Dado que existe um seguidor público para o usuário atual
    Quando faço `GET /users/me/followers?limit=20`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "userId": "<any-string>",
          "displayName": "Seguidor Público",
          "avatarUrl": "<any-string>",
          "isFollowing": false
        }
      ],
      "hasMore": false
    }
    """

  Cenário: Seguidores privados não são enriquecidos para outro usuário
    Dado que existe um seguidor privado para o usuário atual
    Quando faço `GET /users/me/followers?limit=20`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "userId": "<any-string>",
          "displayName": "",
          "avatarUrl": ""
        }
      ]
    }
    """
