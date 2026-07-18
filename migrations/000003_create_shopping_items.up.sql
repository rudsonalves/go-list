CREATE TABLE shopping_items (
    id UUID PRIMARY KEY,
    list_id UUID NOT NULL,
    description TEXT NOT NULL,
    quantity INTEGER NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT shopping_items_list_fk
        FOREIGN KEY (list_id)
        REFERENCES shopping_lists (id)
        ON DELETE CASCADE,
    CONSTRAINT shopping_items_description_not_blank
        CHECK (BTRIM(description) <> ''),
    CONSTRAINT shopping_items_quantity_positive
        CHECK (quantity > 0),
    CONSTRAINT shopping_items_status_valid
        CHECK (status IN ('pending', 'purchased'))
);

CREATE INDEX shopping_items_list_id_idx
    ON shopping_items (list_id);
