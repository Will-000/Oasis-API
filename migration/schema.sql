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
    email VARCHAR(255) UNIQUE,
    email_verified TIMESTAMPTZ,
    phone VARCHAR(50) UNIQUE,
    phone_verified TIMESTAMPTZ,
    status user_status DEFAULT 'offline',
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted TIMESTAMPTZ,
    profile TEXT,
    bio TEXT,
    role_id INT NOT NULL REFERENCES role(id) ON DELETE RESTRICT,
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
    deleted TIMESTAMPTZ,
    description TEXT NOT NULL DEFAULT 'No description...',
    metadata JSONB NOT NULL DEFAULT '{}',
    thumb_path TEXT,
    thumb_url TEXT,
    private BOOL NOT NULL DEFAULT TRUE,
    owner_id INT REFERENCES "user"(id) ON DELETE SET NULL
);

-- Media types
CREATE TABLE media_type (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL,
    created TIMESTAMPTZ,
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB NOT NULL DEFAULT '{}'
);

-- Media data
CREATE TABLE media (
    id SERIAL PRIMARY KEY,
    type INT REFERENCES media_type(id) ON DELETE RESTRICT,
    file_path TEXT UNIQUE,
    url TEXT UNIQUE,
    folder_id INT REFERENCES folder(id) ON DELETE CASCADE,
    parent_id INT REFERENCES media(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL DEFAULT 'Untitled',
    description TEXT NOT NULL DEFAULT 'No description...',
    domain TEXT NOT NULL DEFAULT 'Unknown',
    thumb_path TEXT,
    thumb_url TEXT,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted TIMESTAMPTZ,
    metadata JSONB NOT NULL DEFAULT '{}',
    file_type TEXT,
    duration FLOAT,
    private BOOL NOT NULL DEFAULT TRUE,
    owner_id INT REFERENCES "user"(id) ON DELETE SET NULL
);

-- Global Tag Data
CREATE TABLE tag (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB NOT NULL DEFAULT '{}',
    user_id INT REFERENCES "user"(id) ON DELETE SET NULL
);

CREATE TABLE tag_aliases (
    alias VARCHAR(255) UNIQUE PRIMARY KEY,
    tag_id INT NOT NULL REFERENCES tag(id) ON DELETE CASCADE,
    metadata JSONB NOT NULL DEFAULT '{}',
    user_id INT REFERENCES "user"(id) ON DELETE SET NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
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
    PRIMARY KEY (collection_id, media_id, type)
);

-- N:M Media-Media Junction
CREATE TABLE media_media (
    parent_id INT REFERENCES media(id) ON DELETE CASCADE,
    child_id INT REFERENCES media(id) ON DELETE CASCADE,
    type VARCHAR(255) NOT NULL DEFAULT 'Related',
    PRIMARY KEY (parent_id, child_id, type)
);

-- N:M Media-Tag Junction
CREATE TABLE media_tag (
    media_id INT REFERENCES media(id) ON DELETE CASCADE,
    tag_id INT REFERENCES tag(id) ON DELETE CASCADE,
    PRIMARY KEY (media_id, tag_id)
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
    user_id INT REFERENCES "user"(id) ON DELETE SET NULL
);

-- Comment Data
CREATE TABLE comment (
    id BIGSERIAL PRIMARY KEY,
    media_id INT REFERENCES media(id) ON DELETE CASCADE,
    user_id INT REFERENCES "user"(id) ON DELETE SET NULL,
    parent_id INT REFERENCES comment(id) ON DELETE SET NULL,
    body TEXT NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB NOT NULL DEFAULT '{}'
);

-- Entity Indexes
CREATE INDEX idx_folder_parent_id ON folder(parent_id);
CREATE INDEX idx_collection_parent_id ON collection(parent_id);
CREATE INDEX idx_collection_owner_id ON collection(owner_id);
CREATE INDEX idx_media_folder_id ON media(folder_id);
CREATE INDEX idx_media_owner_id ON media(owner_id);

-- Junction Indexes
CREATE INDEX idx_user_user_a_id ON user_user(user_a_id);
CREATE INDEX idx_user_user_b_id ON user_user(user_b_id);
CREATE INDEX idx_user_media_user_id ON user_media(user_id);
CREATE INDEX idx_user_media_media_id ON user_media(media_id);
CREATE INDEX idx_user_collection_user_id ON user_collection(user_id);
CREATE INDEX idx_user_collection_collection_id ON user_collection(collection_id);
CREATE INDEX idx_collection_media_collection_id ON collection_media(collection_id);
CREATE INDEX idx_collection_media_media_id ON collection_media(media_id);
CREATE INDEX idx_media_media_parent_id ON media_media(parent_id);
CREATE INDEX idx_media_media_child_id ON media_media(child_id);
CREATE INDEX idx_media_tag_media_id ON media_tag(media_id);
CREATE INDEX idx_media_tag_tag_id ON media_tag(tag_id);

-- Utility Indexes
CREATE INDEX idx_user_email ON "user"(email) WHERE deleted IS NULL;
CREATE INDEX idx_queue_media_id ON queue(media_id);
CREATE INDEX idx_queue_user_id ON queue(user_id);
CREATE INDEX idx_queue_status_priority ON queue(status, priority DESC);
CREATE INDEX idx_tag_aliases_id ON tag_aliases(tag_id);
CREATE INDEX idx_comment_media_id ON comment(media_id);
CREATE INDEX idx_user_active_id ON "user"(id) WHERE deleted IS NULL;
CREATE INDEX idx_collection_active_id ON collection(id) WHERE deleted IS NULL;
CREATE INDEX idx_media_active_id ON media(id) WHERE deleted IS NULL;
