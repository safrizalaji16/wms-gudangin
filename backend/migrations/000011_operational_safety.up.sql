CREATE TABLE roles (
    role_pk    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    role_code  VARCHAR(50) NOT NULL UNIQUE,
    role_name  VARCHAR(100) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO roles (role_code, role_name) VALUES
    ('OWNER', 'Owner'),
    ('ADMIN', 'Admin'),
    ('WAREHOUSE_STAFF', 'Warehouse Staff')
ON CONFLICT (role_code) DO NOTHING;

CREATE TABLE users (
    user_pk       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    role_id       UUID NOT NULL,
    name          VARCHAR(255) NOT NULL,
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT users_role_fk FOREIGN KEY (role_id)
        REFERENCES roles (role_pk)
);

CREATE TABLE audit_logs (
    audit_pk      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID,
    action        VARCHAR(100) NOT NULL,
    entity_type   VARCHAR(100) NOT NULL,
    entity_id     UUID,
    description   TEXT,
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT audit_logs_user_fk FOREIGN KEY (user_id)
        REFERENCES users (user_pk)
);

CREATE TABLE stock_adjustments (
    adjustment_pk UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    adjustment_no VARCHAR(100) NOT NULL UNIQUE,
    warehouse_id  UUID NOT NULL,
    note          TEXT,
    created_by    UUID,
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT stock_adjustments_warehouse_fk FOREIGN KEY (warehouse_id)
        REFERENCES warehouses (whs_pk),
    CONSTRAINT stock_adjustments_user_fk FOREIGN KEY (created_by)
        REFERENCES users (user_pk)
);

CREATE TABLE stock_adjustment_items (
    adjustment_item_pk UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    adjustment_id      UUID NOT NULL,
    product_id         UUID NOT NULL,
    qty_pcs            INT NOT NULL,
    balance_after_pcs  INT NOT NULL,
    created_at         TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT stock_adjustment_items_header_fk FOREIGN KEY (adjustment_id)
        REFERENCES stock_adjustments (adjustment_pk)
        ON DELETE CASCADE,
    CONSTRAINT stock_adjustment_items_product_fk FOREIGN KEY (product_id)
        REFERENCES products (product_pk),
    CONSTRAINT stock_adjustment_items_qty_not_zero CHECK (qty_pcs <> 0),
    CONSTRAINT stock_adjustment_items_balance_non_negative CHECK (balance_after_pcs >= 0)
);

CREATE TABLE stock_opnames (
    opname_pk    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    opname_no    VARCHAR(100) NOT NULL UNIQUE,
    warehouse_id UUID NOT NULL,
    status       VARCHAR(50) NOT NULL DEFAULT 'DRAFT',
    note         TEXT,
    created_by   UUID,
    created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT stock_opnames_warehouse_fk FOREIGN KEY (warehouse_id)
        REFERENCES warehouses (whs_pk),
    CONSTRAINT stock_opnames_user_fk FOREIGN KEY (created_by)
        REFERENCES users (user_pk)
);

CREATE TABLE stock_opname_items (
    opname_item_pk UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    opname_id      UUID NOT NULL,
    product_id     UUID NOT NULL,
    system_pcs     INT NOT NULL DEFAULT 0,
    counted_pcs    INT NOT NULL,
    difference_pcs INT NOT NULL,
    adjustment_id  UUID,
    created_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT stock_opname_items_header_fk FOREIGN KEY (opname_id)
        REFERENCES stock_opnames (opname_pk)
        ON DELETE CASCADE,
    CONSTRAINT stock_opname_items_product_fk FOREIGN KEY (product_id)
        REFERENCES products (product_pk),
    CONSTRAINT stock_opname_items_adjustment_fk FOREIGN KEY (adjustment_id)
        REFERENCES stock_adjustments (adjustment_pk),
    CONSTRAINT stock_opname_items_counted_non_negative CHECK (counted_pcs >= 0)
);

CREATE INDEX idx_users_role_id ON users (role_id);
CREATE INDEX idx_audit_logs_user_id ON audit_logs (user_id);
CREATE INDEX idx_audit_logs_entity ON audit_logs (entity_type, entity_id);
CREATE INDEX idx_stock_adjustments_warehouse_id ON stock_adjustments (warehouse_id);
CREATE INDEX idx_stock_adjustment_items_product_id ON stock_adjustment_items (product_id);
CREATE INDEX idx_stock_opnames_warehouse_id ON stock_opnames (warehouse_id);
CREATE INDEX idx_stock_opname_items_product_id ON stock_opname_items (product_id);
