# Oasis API
A RESTful social media API built with Go and PostgreSQL. The project used Docker Compose to run the database and Go server, and [sqlc](http://sqlc.dev/) to generate type-safe Go code from the raw SQL queries.

## Features

### Available Now
- Admin login and profile selection
- Profile creation, updates, deactivation, recovery, and deletion
	- Profile-to-profile relationships
- Role management and privilege-based authorization
- Profile session management with refresh tokens and JWT access tokens
- Configurable pagination, filtering, and sorting for role lists

### Planned
- Account management and banning
- Profile-to-media and profile-to-collection relationships
- Local folder records
- Virtual media collection management
	- Collection to media relationships
- Media and collection management
- Media relationships, types, and tags
- Tag alias
- Task queues
- Comments

*The database schema describes planned data concepts as well as current functionality many schema table and fields do not currently have corresponding API endpoint yet. See [`migrations/init.sql`](migrations/init.sql)*

## File Structure
```
Oasis-API/
   ├─ cmd/server/main.go        # Main file
   ├─ internal/
   │  ├─ api/                   # API handlers, models, SQL queries, and services
   │  ├─ bootstraps/            # Initial setup, including the admin user
   │  ├─ config/                # Config Manager
   │  ├─ middleware/            # JWT authentication middleware
   │  ├─ oasis_db/              # sqlc-generated database code
   │  └─ util/                  # Shared utility functions
   ├─ migrations/               # Database schema and migrations
   ├─ compose.yaml              # Local Docker Compose services
   ├─ config.json               # Live application settings
   ├─ Dockerfile                # Go server image
   └─ sqlc.yaml                 # sqlc config
```

## Prerequisites
* Docker and Docker Compose
* Go 1.26.9 (If running server outside Docker)
* sqlc v1.31.1 (If regenerating database code)

## Getting Started 
1. Clone the repository:
	```
	git clone "https://github.com/Will-000/Oasis-API"
	cd Oasis-API
	```
2. Review config.json and adjust secret values. DO NOT USE DEFAULT Admin_Password or JWT_Secret!
3. Start the service:
	```
	docker compose up --build
	```
	To run the services in the background:
	```
	docker compose up --build -d
	```
4.  Check the server logs:
	```
	docker compose logs -f
	```

The API will be available at "http://localhost:8080/api/v1/". If you wish to change the posts modify them in the compose.yaml.

To stop the service:
```
docker compose down
```

To remove the local database volumes as well:
```
docker compose down -v
```

## Configuration

| Setting            | Description                                                           | Default                                  |
| ------------------ | --------------------------------------------------------------------- | ---------------------------------------- |
| Bootstraps         |                                                                       |                                          |
| Admin_Email        | Admin account email.                                                  | admin@oasis.com                          |
| Admin_Password     | Admin account password.                                               | [set locally] do not use default values! |
| Admin_Username     | Admin profile username.                                               | Admin                                    |
| Admin_Handle       | Admin profile handle.                                                 | Admin                                    |
| JWT_Secret         | JWT token secret signing key.                                         | [set locally] do not use default values! |
|                    |                                                                       |                                          |
| Privilege          | These values are used for authorizing endpoints.                      |                                          |
| User               | Default user privilege value.                                         | 10                                       |
| Moderator          | Default moderator privilege value.                                    | 50                                       |
| Admin              | Default admin privilege value.                                        | 100                                      |
|                    |                                                                       |                                          |
| Permissions        | These values managed in the profile_x_state, separate from privilege. |                                          |
| View               | Required permission value to view private media and collections.      | 50                                       |
| Edit               | Required permission value to edit media and collections.              | 100                                      |
|                    |                                                                       |                                          |
| Tokens             | Token durations.                                                      |                                          |
| Refresh_Token      | Secure-cookie refresh token duration.                                 | 720H                                     |
| Profile_Token      | JWT access token duration.                                            | 1H30M                                    |
|                    |                                                                       |                                          |
| Paginated_Defaults | Multi-field query default values.                                     |                                          |
| Role               |                                                                       |                                          |
| Limit              | Selected record limit.                                                | 20                                       |
| Max_Limit          | Max record limit.                                                     | 100                                      |
| Offset             | Record offset value.                                                  | 0                                        |
| Field              | Sort field.                                                           | id                                       |
| Direction          | Sort direction, use "ASC" or "DESC"                                   | "ASC"                                    |

## API
Base URL: "http://localhost:8080/api/v1/"

| Method | Endpoint           | Description                                                                                                                                                                                                                                   | Authentication                                                                    |
| ------ | ------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------- |
| POST   | /auth              | Log into a profile or view available profiles, use a json body:<br><br>{<br>    "email": "user@oasis.com",<br>	"password": "password",<br>    "profile_id": 1<br>}                                                                            |                                                                                   |
| PATCH  | /auth              | Refresh JWT token, use json body:<br><br>{<br>    "active_profile_token": "token"<br>}                                                                                                                                                        | Cookie refresh_token.                                                             |
| GET    | /profiles          | Get the selected profile, use json body:<br><br>{<br>	"id": 1<br>}                                                                                                                                                                            |                                                                                   |
| PATCH  | /profiles          | Update general profile fields, use json body:<br><br>{<br>"id": 1,<br>"username": "new username",<br>"profile_picture": "new profile picture string",<br>"bio": "new bio",<br>"metadata": {<br><br>    }<br>}                                 | JWT token corresponding to the requested id.                                      |
| PATCH  | /profiles/handle   | Update profile handle, use json body:<br><br>{<br>"id": 2,<br>"handle": "new handle"<br>}                                                                                                                                                     | JWT token corresponding to the requested id.                                      |
| DELETE | /profiles          | Deactivate the selected profile, use json body:<br><br>{<br>"id": 1<br>}                                                                                                                                                                      | JWT token corresponding to the requested id or a minimum of moderator privilege.  |
| PATCH  | /profiles/recover  | Recover deactivated profile, use json body:<br><br>{<br>"id": 1<br>}                                                                                                                                                                          | JWT token corresponding to the requested id.                                      |
| DELETE | /profiles/delete   | Delete the selected profile, use json body:<br><br>{<br>"id": 1<br>}                                                                                                                                                                          | JWT token corresponding to the requested id or a minimum of moderator privilege.  |
| POST   | /profiles          | Create profile, use json body:<br><br>{<br>  "username": "username",<br>  "handle": "handle",<br>  "profile_picture": "profile picture string",<br>  "bio": "bio string",<br>  "is_primary": false,<br>  "metadata": {<br><br>  }<br>}        | Cookie refresh_token.                                                             |
| PATCH  | /profiles/role     | Update profile role, use json body:<br><br>{<br>  "id": 1,<br>  "role_id": 1<br>}                                                                                                                                                             | JWT token with privilege greater than selected role or admin privilege.           |
| GET    | /profiles/relation | Get profile relations with sender or receiver id, use json body:<br><br>{<br>  "sender_id": 1,<br>  "receiver_id": 2,<br>  "type": "relationship"<br>}                                                                                        | JWT Token with user level privilege.                                              |
| POST   | /profile/relation  | Create profile to profile relation, use json body:<br><br>{<br>  "sender_id": 1,<br>  "receiver_id": 2,<br>  "type": "relationship",<br>  "public": false,<br>  "metadata": {<br><br>  }<br>}                                                 | JWT token corresponding to the sender id.                                         |
| DELETE | /profile/relation  | Delete profile to profile relation, use json body:<br><br>{<br>  "sender_id": 1,<br>  "receiver_id": 2<br>}                                                                                                                                   | JWT token corresponding to the sender id or receiver id.                          |
| PATCH  | /profile/relation  | Update profile to profile relation, use json body:<br><br>{<br>  "sender_id": 1,<br>  "receiver_id": 2,<br>  "type": "relationship",<br>  "metadata": {<br><br>  }<br>}                                                                       | JWT token corresponding to the sender id or receiver id.                          |
| GET    | /role              | Get role, use json body:<br><br>{<br>  "id": 1<br>}                                                                                                                                                                                           |                                                                                   |
| GET    | /role/list?        | Get filtered list of roles, use query parameters: <br><br>limit= &<br>offset= &<br>sort= &<br>query= &<br>min_id= &<br>max_id= &<br>min_privilege= &<br>max_privilege= &<br>min_created= &<br>max_created= &<br>min_modified= & max_modified= |                                                                                   |
| POST   | /role              | Create role, use json body:<br><br>{<br>  "name": "name",<br>  "privilege": 50,<br>  "metadata": {<br><br>  }<br>}                                                                                                                            | JWT token with privilege greater than selected privilege or admin privilege.      |
| PATCH  | /role              | Update role, use json body:<br><br>{<br>  "id": 1<br>}                                                                                                                                                                                        | JWT token with privilege greater than selected role privilege or admin privilege. |
| DELETE | /role              | Delete role, use json body:<br><br>{<br>"id": 1<br>}                                                                                                                                                                                          | JWT token with privilege greater than selected role privilege or admin privilege. |
*Working on using query parameters for GET requests. instead of json bodies.*

## Schema
![Database schema](docs/images/schema.png)

## Authentication
The API uses Secure Cookie Refresh Tokens on login and JWT authentication through middleware.
1. A client can login (Post "/auth") to receive a httponly secure Refresh Token cookie over https and a JWT Token. 
	1. Hashed refresh Tokens are stored in the sessions table.
2. The JWT Token is used as a bearer token to authorize certain endpoints. 
3. The JWT Token  can be refreshed with the "PATCH /auth" endpoint.
	1. Both Refresh Token and JWT Token durations can be modified in the configs.

## Database and sqlc
The database schema is in `migrations/` . SQL query files are maintained alongside the relevant API code, and sqlc generates Go database code in `internal/oasis_db/`.

After changing SQL queries or the sqlc configuration, regenerate the code with:
```
sqlc generate
```

You can test changes before committing with:
```
sqlc vet
```

*Database migrations are currently not implemented.*

## Security Note
- Working on a method to production secrets out of config.json and container images.
- Use strong, unique credentials and signing keys outside of local development.

## Contributing
Contributions are welcome. Please open an issue to discuss substantial changes.

## License
MIT.