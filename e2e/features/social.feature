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

  @aws-only
  Cenário: Feed mostra atividades de usuários seguidos
    Dado que estou autenticado como segundo usuário
    E que o segundo usuário atualiza seu perfil como público
    E que eu sigo o segundo usuário
    E que o segundo usuário tem uma atividade "RATED" da série "Naruto" com nota 8
    Quando faço `GET /feed`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "activityType": "RATED",
          "mediaTitle": "Naruto"
        }
      ]
    }
    """

  Cenário: Discovery retorna usuários com afinidade
    Dado que estou autenticado como segundo usuário
    E que o segundo usuário atualiza seu perfil como público
    E que a série "Naruto" existe no catálogo
    E que eu acompanho "Naruto" como "COMPLETED"
    E que o segundo usuário também acompanha "Naruto" como "COMPLETED"
    Quando faço `GET /discover?limit=5`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "userId": "<second_user_id>",
          "displayName": "<any-string>",
          "affinityScore": "<any-number>"
        }
      ]
    }
    """
