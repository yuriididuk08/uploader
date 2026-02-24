CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username TEXT UNIQUE,
    password TEXT,
    created_at TIMESTAMP DEFAULT now()
);

CREATE TABLE files (
    id UUID PRIMARY KEY,
    user_id UUID,
    filename TEXT,
    path TEXT,
    size BIGINT,
    created_at TIMESTAMP DEFAULT now()
);

CREATE TABLE operations (
    id SERIAL PRIMARY KEY,
    user_id UUID,
    action TEXT,
    entity_id TEXT,
    created_at TIMESTAMP DEFAULT now()
);