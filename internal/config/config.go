package config

type Bootstraps struct {
	AdminEmain    string `json:"Admin_Email"`
	AdminPassword string `json:"Admin_Password"`
	AdminUsername string `json:"Admin_Username"`
	AdminHandle   string `json:"Admin_Handle"`
	JWTSecret     string `json:"JWT_Secret"`
}

type Privileges struct {
	UserPrivilege      int32 `json:"User"`
	ModeratorPrivilege int32 `json:"Moderator"`
	AdminPrivilege     int32 `json:"Admin"`
}

type Permissions struct {
	ViewPermission int32 `json:"View"`
	EditPermission int32 `json:"Edit"`
}

type Tokens struct {
	RefreshToken Duration `json:"Refresh_Token"`
	ProfileToken Duration `json:"Profile_Token"`
}

type QueryValues struct {
	Limit     int32  `json:"Limit"`
	MaxLimit  int32  `json:"Max_Limit"`
	Offset    int32  `json:"Offset"`
	Field     string `json:"Field"`
	Direction string `json:"Direction"`
}

type PaginatedDefaults struct {
	Role QueryValues `json:"Role"`
}

type Argon2idParams struct {
	ArgonMemory     int32
	ArgonIterations int32
	ArgonThreads    int32
	ArgonKeyLen     int32
	SaltLen         int32
}

type Config struct {
	Bootstrap        Bootstraps        `json:"Bootstraps"`
	Privilege        Privileges        `json:"Privileges"`
	Permission       Permissions       `json:"Permissions"`
	Token            Tokens            `json:"Tokens"`
	PaginatedDefault PaginatedDefaults `json:"Paginated_Defaults"`
	ArgonParams      Argon2idParams    `json:"Argon_Params"`
}
