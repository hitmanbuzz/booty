CREATE TYPE CONVERSATION_TYPE AS ENUM ('direct', 'group');

CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    name          VARCHAR(50) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Conversations
-- `optional` mean they can be null depending on what type of conversation is created
CREATE TABLE conversations (
    id           BIGSERIAL PRIMARY KEY,
    type         CONVERSATION_TYPE NOT NULL,
    name         VARCHAR(50), -- optional
    creator_id   BIGINT REFERENCES users(id), -- optional
    direct_user1 BIGINT REFERENCES users(id), -- optional
    direct_user2 BIGINT REFERENCES users(id), -- optional
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT direct_shape CHECK (
        (type = 'direct' AND direct_user1 IS NOT NULL
                          AND direct_user2 IS NOT NULL
                          AND name IS NULL AND creator_id IS NULL)
        OR
        (type = 'group'  AND direct_user1 IS NULL AND direct_user2 IS NULL)
    ),
    CONSTRAINT direct_order CHECK (
        type <> 'direct' OR direct_user1 < direct_user2
    )
);

CREATE UNIQUE INDEX unique_direct_conversation 
ON conversations (direct_user1, direct_user2) 
WHERE type = 'direct';

CREATE UNIQUE INDEX unique_group_name 
ON conversations (name) 
WHERE type = 'group';

-- Conversation Members
CREATE TABLE conversation_members (
    conversation_id BIGINT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    user_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role            VARCHAR(16) NOT NULL DEFAULT 'member',
    joined_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (conversation_id, user_id) -- nice way of putting certain fields as PRIMARY KEY
);

CREATE INDEX conversation_members_user_idx ON conversation_members (user_id);

-- Message
CREATE TABLE messages (
    id              BIGSERIAL PRIMARY KEY,
    conversation_id BIGINT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE, -- group or user id
    sender_id       BIGINT NOT NULL REFERENCES users(id),
    data            TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (length(data) <= 2000) -- should be same as the one on the server
);

CREATE INDEX messages_conversation_id_desc
    ON messages (conversation_id, id DESC);
