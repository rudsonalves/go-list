CREATE TABLE shopping_lists (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT shopping_lists_name_not_blank
        CHECK (BTRIM(name) <> '')
);

CREATE TABLE memberships (
    id UUID PRIMARY KEY,
    list_id UUID NOT NULL,
    user_id UUID NOT NULL,
    role TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT memberships_list_fk
        FOREIGN KEY (list_id)
        REFERENCES shopping_lists (id)
        ON DELETE CASCADE,
    CONSTRAINT memberships_user_fk
        FOREIGN KEY (user_id)
        REFERENCES users (id),
    CONSTRAINT memberships_role_valid
        CHECK (role IN ('owner', 'editor', 'viewer')),
    CONSTRAINT memberships_list_user_unique
        UNIQUE (list_id, user_id)
);

CREATE UNIQUE INDEX memberships_one_owner_per_list
    ON memberships (list_id)
    WHERE role = 'owner';

CREATE INDEX memberships_user_id_idx
    ON memberships (user_id);
