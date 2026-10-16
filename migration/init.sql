-- ENUM types
CREATE TYPE user_status AS ENUM ('offline', 'online');
CREATE TYPE permissions AS ENUM ('none', 'view', 'edit', 'owner');
CREATE TYPE task_status AS ENUM ('pending', 'processing', 'completed', 'failed');

-- Role Data
CREATE TABLE role (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB NOT NULL DEFAULT '{}'
);

-- User Data
CREATE TABLE "user" (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    status user_status DEFAULT 'offline',
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    profile TEXT,
    bio TEXT,
    role_id INT REFERENCES role(id),
    metadata JSONB NOT NULL DEFAULT '{}'
);

-- Local folders
CREATE TABLE folder (
    id SERIAL PRIMARY KEY,
    path TEXT UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    parent_id INT REFERENCES folder(id) ON DELETE CASCADE
);

-- Virtual media collections
CREATE TABLE collection (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    parent_id INT REFERENCES collection(id) ON DELETE CASCADE,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    description TEXT NOT NULL DEFAULT 'No description...',
    tags VARCHAR(255)[] NOT NULL DEFAULT '{}',
    metadata JSONB NOT NULL DEFAULT '{}',
    thumb_path TEXT,
    thumb_url TEXT,
    private BOOL NOT NULL DEFAULT TRUE,
    owner_id INT REFERENCES "user"(id) ON DELETE CASCADE
);

-- Media data
CREATE TABLE media (
    id SERIAL PRIMARY KEY,
    type VARCHAR(255) NOT NULL,
    file_path TEXT UNIQUE,
    url TEXT UNIQUE,
    folder_id INT REFERENCES folder(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL DEFAULT 'Untitled',
    description TEXT NOT NULL DEFAULT 'No description...',
    domain TEXT NOT NULL DEFAULT 'Unknown',
    thumb_path TEXT,
    thumb_url TEXT,
    added TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created TIMESTAMPTZ,
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    tags VARCHAR(255)[] NOT NULL DEFAULT '{}',
    metadata JSONB NOT NULL DEFAULT '{}',
    file_type TEXT,
    duration FLOAT,
    private BOOL NOT NULL DEFAULT TRUE,
    owner_id INT REFERENCES "user"(id) ON DELETE CASCADE
);

-- N:M User-User Juncion
CREATE TABLE user_user (
    user_a_id INT REFERENCES "user"(id) ON DELETE CASCADE,
    user_b_id INT REFERENCES "user"(id) ON DELETE CASCADE,
    type VARCHAR(255) NOT NULL DEFAULT 'Following',
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB NOT NULL DEFAULT '{}',
    PRIMARY KEY (user_a_id, user_b_id, type)
);

-- N:M User-Media Juncion
CREATE TABLE user_media (
    user_id INT REFERENCES "user"(id) ON DELETE CASCADE,
    media_id INT REFERENCES media(id) ON DELETE CASCADE,
    owned BOOL NOT NULL DEFAULT FALSE,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    viewed INT NOT NULL DEFAULT 0,
    progress FLOAT NOT NULL DEFAULT 0.0,
    "like" BOOL NOT NULL DEFAULT FALSE,
    "dislike" BOOL NOT NULL DEFAULT FALSE,
    favorite BOOL NOT NULL DEFAULT FALSE,
    metadata JSONB NOT NULL DEFAULT '{}',
    permission permissions NOT NULL DEFAULT 'none',
    PRIMARY KEY (user_id, media_id)
);

-- N:M User-Collection Juncion
CREATE TABLE user_collection (
    user_id INT REFERENCES "user"(id) ON DELETE CASCADE,
    collection_id INT REFERENCES collection(id) ON DELETE CASCADE,
    owned BOOL NOT NULL DEFAULT FALSE,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    viewed INT NOT NULL DEFAULT 0,
    progress FLOAT NOT NULL DEFAULT 0.0,
    "like" BOOL NOT NULL DEFAULT FALSE,
    "dislike" BOOL NOT NULL DEFAULT FALSE,
    favorite BOOL NOT NULL DEFAULT FALSE,
    metadata JSONB NOT NULL DEFAULT '{}',
    permission permissions NOT NULL DEFAULT 'none',
    PRIMARY KEY (user_id, collection_id)
);

-- N:M Collection-Media Junction
CREATE TABLE collection_media (
    collection_id INT REFERENCES collection(id) ON DELETE CASCADE,
    media_id INT REFERENCES media(id) ON DELETE CASCADE,
    type VARCHAR(255) NOT NULL DEFAULT 'Related',
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB NOT NULL DEFAULT '{}',
    PRIMARY KEY (collection_id, media_id, type)
);

-- N:M Media-Media Junction
CREATE TABLE media_media (
    parent_id INT REFERENCES media(id) ON DELETE CASCADE,
    child_id INT REFERENCES media(id) ON DELETE CASCADE,
    type VARCHAR(255) NOT NULL DEFAULT 'Related',
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB NOT NULL DEFAULT '{}',
    PRIMARY KEY (parent_id, child_id, type)
);

-- Task queue
CREATE TABLE queue (
    id SERIAL PRIMARY KEY,
    status task_status NOT NULL DEFAULT 'pending',
    error TEXT,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed TIMESTAMPTZ,
    media_type VARCHAR(255) NOT NULL,
    media_url TEXT,
    media_path TEXT,
    media_id INT REFERENCES media(id) ON DELETE CASCADE,
    metadata JSONB NOT NULL DEFAULT '{}',
    task_type VARCHAR(255) NOT NULL,
    priority INT NOT NULL DEFAULT 0,
    source VARCHAR(255) NOT NULL,
    user_id INT REFERENCES "user"(id) ON DELETE CASCADE
);

-- Global Tag Data
CREATE TABLE tag (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB NOT NULL DEFAULT '{}',
    user_id INT REFERENCES "user"(id) ON DELETE CASCADE
);

CREATE TABLE tag_aliases (
    alias VARCHAR(255) UNIQUE PRIMARY KEY,
    tag_id INT NOT NULL REFERENCES tag(id) ON DELETE CASCADE,
    metadata JSONB NOT NULL DEFAULT '{}',
    user_id INT REFERENCES "user"(id) ON DELETE CASCADE
);

CREATE INDEX idx_folder_parent ON folder(parent_id);
CREATE INDEX idx_collection_parent ON collection(parent_id);
CREATE INDEX idx_collection_owner ON collection(owner_id);
CREATE INDEX idx_media_folder ON media(folder_id);
CREATE INDEX idx_media_owner ON media(owner_id);
CREATE INDEX idx_user_user_a ON user_user(user_a_id);
CREATE INDEX idx_user_user_b ON user_user(user_b_id);
CREATE INDEX idx_user_media_user ON user_media(user_id);
CREATE INDEX idx_user_media_media ON user_media(media_id);
CREATE INDEX idx_user_collection_user ON user_collection(user_id);
CREATE INDEX idx_user_collection_collection ON user_collection(collection_id);
CREATE INDEX idx_collection_media_collection ON collection_media(collection_id);
CREATE INDEX idx_collection_media_media ON collection_media(media_id);
CREATE INDEX idx_media_media_parent ON media_media(parent_id);
CREATE INDEX idx_media_media_child ON media_media(child_id);
CREATE INDEX idx_queue_media ON queue(media_id);
CREATE INDEX idx_queue_user ON queue(user_id);
CREATE INDEX idx_tag_aliases ON tag_aliases(tag_id)
