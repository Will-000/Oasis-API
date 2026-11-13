-- ENUM types
CREATE TYPE task_status AS ENUM ('pending', 'processing', 'completed', 'failed');

-- Role Data
CREATE TABLE role (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    privilege INT NOT NULL DEFAULT 0,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB
);

-- User Account
CREATE TABLE account (
    id SERIAL PRIMARY KEY,
    password TEXT,
    email VARCHAR(255) UNIQUE,
    phone VARCHAR(50) UNIQUE,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted TIMESTAMPTZ,
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB
);

-- User Profile
CREATE TABLE profile (
    id SERIAL PRIMARY KEY,
    account_id INT NOT NULL REFERENCES account(id) ON DELETE CASCADE,
    username VARCHAR(255) NOT NULL,
    handle VARCHAR(255) NOT NULL UNIQUE,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted TIMESTAMPTZ,
    profile_picture TEXT NOT NULL DEFAULT '',
    bio TEXT NOT NULL DEFAULT '',
    role_id INT NOT NULL REFERENCES role(id) ON DELETE RESTRICT,
    is_primary BOOL NOT NULL DEFAULT false,
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB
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
    description TEXT,
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB,
    thumb_path TEXT,
    thumb_url TEXT,
    public BOOL NOT NULL DEFAULT FALSE,
    owner_id INT REFERENCES profile(id) ON DELETE SET NULL
);

-- Media types
CREATE TABLE media_type (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB
);

-- Media data
CREATE TABLE media (
    id SERIAL PRIMARY KEY,
    type INT NOT NULL REFERENCES media_type(id) ON DELETE RESTRICT,
    file_path TEXT UNIQUE,
    url TEXT UNIQUE,
    folder_id INT REFERENCES folder(id) ON DELETE CASCADE,
    parent_id INT REFERENCES media(id) ON DELETE CASCADE,
    title VARCHAR(255),
    description TEXT,
    domain TEXT,
    thumb_path TEXT,
    thumb_url TEXT,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted TIMESTAMPTZ,
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB,
    file_type TEXT,
    duration FLOAT,
    public BOOL NOT NULL DEFAULT FALSE,
    owner_id INT REFERENCES profile(id) ON DELETE SET NULL
);

-- Global Tag Data
CREATE TABLE tag (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB,
    creator_id INT REFERENCES profile(id) ON DELETE SET NULL
);

CREATE TABLE tag_aliases (
    alias VARCHAR(255) UNIQUE PRIMARY KEY,
    tag_id INT NOT NULL REFERENCES tag(id) ON DELETE CASCADE,
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB,
    creator_id INT REFERENCES profile(id) ON DELETE SET NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 1:N
CREATE TABLE account_ban_history (
    id SERIAL PRIMARY KEY,
    account_id INT NOT NULL REFERENCES account(id) ON DELETE CASCADE,
    banned_by_id INT REFERENCES profile(id) ON DELETE SET NULL,
    banned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    unbanned_at TIMESTAMPTZ,
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB,
    CHECK (account_id <> banned_by_id)
);

-- 1:N Profile Session
CREATE TABLE profile_session (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id INT NOT NULL REFERENCES account(id) ON DELETE CASCADE,
    hash_token VARCHAR(255) NOT NULL UNIQUE,
    user_agent TEXT,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires TIMESTAMPTZ NOT NULL,
    revoked TIMESTAMPTZ,
    last_used TIMESTAMPTZ
);

-- N:M Profile-Profile Juncion
CREATE TABLE profile_profile (
    send_profile INT NOT NULL REFERENCES profile(id) ON DELETE CASCADE,
    receive_profile INT NOT NULL REFERENCES profile(id) ON DELETE CASCADE,
    type VARCHAR(255) NOT NULL DEFAULT '',
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    public BOOL NOT NULL DEFAULT FALSE,
    blocked BOOL NOT NULL DEFAULT FALSE,
    metadata JSONB DEFAULT '{}'::JSONB,
    PRIMARY KEY (send_profile, receive_profile),
    CHECK (send_profile <> receive_profile)
);

-- N:M Profile-Media Juncion
CREATE TABLE profile_media (
    profile_id INT NOT NULL REFERENCES profile(id) ON DELETE CASCADE,
    media_id INT NOT NULL REFERENCES media(id) ON DELETE CASCADE,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    viewed INT NOT NULL DEFAULT 0,
    progress FLOAT NOT NULL DEFAULT 0.0,
    "like" BOOL NOT NULL DEFAULT FALSE,
    "dislike" BOOL NOT NULL DEFAULT FALSE,
    favorite BOOL NOT NULL DEFAULT FALSE,
    public BOOL NOT NULL DEFAULT FALSE,
    permission INT NOT NULL DEFAULT 0,
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB,
    PRIMARY KEY (profile_id, media_id)
);

-- N:M Profile-Collection Juncion
CREATE TABLE profile_collection (
    profile_id INT REFERENCES profile(id) ON DELETE CASCADE,
    collection_id INT REFERENCES collection(id) ON DELETE CASCADE,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    viewed INT NOT NULL DEFAULT 0,
    progress FLOAT NOT NULL DEFAULT 0.0,
    "like" BOOL NOT NULL DEFAULT FALSE,
    "dislike" BOOL NOT NULL DEFAULT FALSE,
    favorite BOOL NOT NULL DEFAULT FALSE,
    public BOOL NOT NULL DEFAULT FALSE,
    permission INT NOT NULL DEFAULT 0,
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB,
    PRIMARY KEY (profile_id, collection_id)
);

-- N:M Collection-Media Junction
CREATE TABLE collection_media (
    collection_id INT REFERENCES collection(id) ON DELETE CASCADE,
    media_id INT REFERENCES media(id) ON DELETE CASCADE,
    type VARCHAR(255) NOT NULL DEFAULT 'Related',
    public BOOL NOT NULL DEFAULT FALSE,
    owner_id INT REFERENCES profile(id) ON DELETE SET NULL,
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
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB,
    task_type VARCHAR(255) NOT NULL,
    priority INT NOT NULL DEFAULT 0,
    source VARCHAR(255) NOT NULL,
    profile_id INT REFERENCES profile(id) ON DELETE SET NULL
);

-- Comment Data
CREATE TABLE comment (
    id BIGSERIAL PRIMARY KEY,
    media_id INT REFERENCES media(id) ON DELETE CASCADE,
    profile_id INT REFERENCES profile(id) ON DELETE SET NULL,
    parent_id INT REFERENCES comment(id) ON DELETE SET NULL,
    body TEXT NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB
);

-- Entity Indexes
CREATE INDEX idx_profile_role_id ON profile(role_id);
CREATE INDEX idx_folder_parent_id ON folder(parent_id);
CREATE INDEX idx_collection_parent_id ON collection(parent_id);
CREATE INDEX idx_collection_owner_id ON collection(owner_id);
CREATE INDEX idx_media_folder_id ON media(folder_id);
CREATE INDEX idx_media_owner_id ON media(owner_id);

-- Junction Indexes
CREATE INDEX idx_account_ban_history_account_id ON account_ban_history(account_id);
CREATE INDEX idx_account_ban_history_banned_by_id ON account_ban_history(banned_by_id);
CREATE INDEX idx_profile_profile_a_id ON profile_profile(send_profile);
CREATE INDEX idx_profile_profile_b_id ON profile_profile(receive_profile);
CREATE INDEX idx_profile_media_profile_id ON profile_media(profile_id);
CREATE INDEX idx_profile_media_media_id ON profile_media(media_id);
CREATE INDEX idx_profile_collection_profile_id ON profile_collection(profile_id);
CREATE INDEX idx_profile_collection_collection_id ON profile_collection(collection_id);
CREATE INDEX idx_collection_media_collection_id ON collection_media(collection_id);
CREATE INDEX idx_collection_media_media_id ON collection_media(media_id);
CREATE INDEX idx_media_media_parent_id ON media_media(parent_id);
CREATE INDEX idx_media_media_child_id ON media_media(child_id);
CREATE INDEX idx_media_tag_media_id ON media_tag(media_id);
CREATE INDEX idx_media_tag_tag_id ON media_tag(tag_id);

-- Utility Indexes
CREATE INDEX idx_queue_media_id ON queue(media_id);
CREATE INDEX idx_queue_profile_id ON queue(profile_id);
CREATE INDEX idx_queue_status_priority ON queue(status, priority DESC);
CREATE INDEX idx_tag_aliases_id ON tag_aliases(tag_id);
CREATE INDEX idx_comment_media_id ON comment(media_id);
CREATE INDEX idx_profile_active_id ON profile(id) WHERE deleted IS NULL;
CREATE INDEX idx_collection_active_id ON collection(id) WHERE deleted IS NULL;
CREATE INDEX idx_media_active_id ON media(id) WHERE deleted IS NULL;
CREATE INDEX idx_profile_session_lookup ON profile_session(hash_token) WHERE revoked IS NULL;
