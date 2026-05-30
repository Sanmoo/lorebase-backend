# Avatar Upload API

Public API contract for uploading the authenticated user's avatar.

## Endpoint

Public BFF/frontend endpoint:

```http
PUT /users/me/avatar
Authorization: Bearer <token>
Content-Type: multipart/form-data
```

Note: `PUT /profiles/me/avatar` is an internal backend route used behind the BFF and should not be called by frontend clients.

## Request

Send a `multipart/form-data` request with one required file field:

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `avatar` | file | yes | The avatar image to store for the authenticated user. |

### Frontend responsibilities

- Convert HEIC/HEIF images before upload. The backend does not accept HEIC or HEIF.
- Compress and/or resize the image before upload as needed for the app experience.
- Ensure the uploaded file is no larger than `10 MB`.

### Accepted content types

The backend accepts only:

- `image/jpeg`
- `image/png`
- `image/webp`

Supported image type is validated from the actual uploaded file bytes using content sniffing, not only from the multipart part's declared `Content-Type` header.

## Success response

Status: `200 OK`

The response body is the updated profile. `avatarUrl` contains the new public avatar URL.

```json
{
  "userId": "abc",
  "displayName": "Fulano",
  "avatarUrl": "https://.../avatars/abc/avatar-id.webp",
  "isPublic": true,
  "followingCount": 0,
  "followerCount": 0,
  "isFollowedByMe": false,
  "createdAt": "2026-05-30T12:00:00Z",
  "updatedAt": "2026-05-30T12:00:00Z"
}
```

## Error responses

| Status | Code | When |
| ---: | --- | --- |
| `401` | `UNAUTHORIZED` | Missing, invalid, or expired bearer token. |
| `400` | `VALIDATION_ERROR` | Invalid multipart form data or missing `avatar` field. |
| `413` | `PAYLOAD_TOO_LARGE` | The avatar file is larger than `10 MB`. |
| `415` | `UNSUPPORTED_MEDIA_TYPE` | The avatar is not JPEG, PNG, or WebP. |
| `502` | `UPLOAD_FAILED` | The backend could not upload the avatar to storage. |
| `500` | `PROFILE_UPDATE_FAILED` | The backend uploaded the avatar but could not update the profile. |
