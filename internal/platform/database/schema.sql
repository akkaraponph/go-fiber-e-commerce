CREATE TABLE IF NOT EXISTS user_roles (
    id varchar(50) PRIMARY KEY,
    role_name varchar(50) NOT NULL UNIQUE,
    description text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

INSERT INTO user_roles (id, role_name, description) VALUES
    ('admin', 'ADMIN', 'Manages the example store'),
    ('seller', 'SELLER', 'Manages catalog and fulfillment'),
    ('customer', 'CUSTOMER', 'Shops and reviews purchases'),
    ('user', 'USER', 'Legacy customer role')
ON CONFLICT DO NOTHING;

ALTER TABLE users ADD COLUMN IF NOT EXISTS email_verified_at timestamptz;
ALTER TABLE users ADD COLUMN IF NOT EXISTS created_by uuid REFERENCES users(id);
CREATE UNIQUE INDEX IF NOT EXISTS users_email_unique ON users (lower(email)) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS users_username_unique ON users (lower(username)) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS user_permissions (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    role_id varchar(50) NOT NULL REFERENCES user_roles(id),
    permission varchar(100) NOT NULL,
    permission_type varchar(50) NOT NULL DEFAULT 'allow',
    effective_date timestamptz NOT NULL DEFAULT now(),
    description text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    UNIQUE(role_id, permission)
);
INSERT INTO user_permissions (role_id,permission) VALUES
    ('admin','catalog:write'), ('admin','orders:fulfill'), ('admin','coupons:write'),
    ('admin','reviews:moderate'), ('admin','accounts:write'), ('admin','audit:read'),
    ('seller','catalog:write'), ('seller','orders:fulfill')
ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS user_profiles (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id uuid NOT NULL UNIQUE REFERENCES users(id),
    profile_picture varchar(255) NOT NULL DEFAULT '',
    preferences jsonb NOT NULL DEFAULT '{}',
    date_of_birth date,
    social_media_links jsonb NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id uuid NOT NULL REFERENCES users(id),
    token char(64) NOT NULL UNIQUE,
    access_token char(64) NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    access_expires_at timestamptz NOT NULL,
    used boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE IF NOT EXISTS oauth_providers (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    provider_name varchar(100) NOT NULL UNIQUE,
    client_id text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS oauth_access_tokens (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id uuid NOT NULL REFERENCES users(id),
    provider_id uuid NOT NULL REFERENCES oauth_providers(id),
    provider_subject text NOT NULL,
    access_token text NOT NULL,
    token_type varchar(50) NOT NULL,
    expires_in integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    UNIQUE(provider_id, provider_subject),
    UNIQUE(user_id, provider_id)
);
CREATE TABLE IF NOT EXISTS oauth_refresh_tokens (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id uuid NOT NULL REFERENCES users(id),
    provider_id uuid NOT NULL REFERENCES oauth_providers(id),
    refresh_token text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    UNIQUE(user_id, provider_id)
);
CREATE TABLE IF NOT EXISTS oauth_states (
    state_hash char(64) PRIMARY KEY,
    user_id uuid REFERENCES users(id),
    verifier text NOT NULL,
    expires_at timestamptz NOT NULL
);

CREATE TABLE IF NOT EXISTS emails (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id uuid NOT NULL REFERENCES users(id),
    temporal_id uuid,
    recipient_email varchar(254) NOT NULL,
    subject text NOT NULL,
    body text NOT NULL,
    status varchar(50) NOT NULL DEFAULT 'queued',
    sent_at timestamptz,
    failed_reason text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS otps (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id uuid NOT NULL REFERENCES users(id),
    temporal_id uuid NOT NULL,
    purpose varchar(50) NOT NULL,
    otp char(64) NOT NULL,
    expires_at timestamptz NOT NULL,
    used boolean NOT NULL DEFAULT false,
    attempts integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE INDEX IF NOT EXISTS otps_user_purpose_idx ON otps(user_id,purpose,created_at DESC);

CREATE TABLE IF NOT EXISTS categories (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    name varchar(100) NOT NULL,
    created_by uuid NOT NULL REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE UNIQUE INDEX IF NOT EXISTS categories_name_unique ON categories(lower(name)) WHERE deleted_at IS NULL;
CREATE TABLE IF NOT EXISTS products (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    name varchar(150) NOT NULL,
    description text NOT NULL DEFAULT '',
    category_id uuid NOT NULL REFERENCES categories(id),
    base_price_minor bigint NOT NULL CHECK(base_price_minor >= 0),
    created_by uuid NOT NULL REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE INDEX IF NOT EXISTS products_category_idx ON products(category_id);
CREATE TABLE IF NOT EXISTS product_images (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id uuid NOT NULL REFERENCES products(id),
    image_url varchar(255) NOT NULL,
    is_primary boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE UNIQUE INDEX IF NOT EXISTS product_one_primary_image ON product_images(product_id) WHERE is_primary AND deleted_at IS NULL;
CREATE TABLE IF NOT EXISTS product_variants (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id uuid NOT NULL REFERENCES products(id),
    variant_name varchar(100) NOT NULL,
    variant_value varchar(100) NOT NULL,
    price_adjustment_minor bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    UNIQUE(product_id,id)
);
CREATE UNIQUE INDEX IF NOT EXISTS product_variants_name_value ON product_variants(product_id,lower(variant_name),lower(variant_value)) WHERE deleted_at IS NULL;
CREATE TABLE IF NOT EXISTS inventories (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id uuid NOT NULL UNIQUE REFERENCES products(id),
    quantity bigint NOT NULL CHECK(quantity >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE IF NOT EXISTS coupons (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    code varchar(50) NOT NULL UNIQUE,
    description text NOT NULL DEFAULT '',
    discount_type varchar(50) NOT NULL CHECK(discount_type IN ('fixed','percent')),
    discount_value bigint NOT NULL CHECK(discount_value > 0 AND (discount_type <> 'percent' OR discount_value <= 100)),
    start_date timestamptz NOT NULL,
    end_date timestamptz NOT NULL CHECK(end_date > start_date),
    created_by uuid NOT NULL REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE TABLE IF NOT EXISTS applied_coupons (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id uuid NOT NULL UNIQUE REFERENCES orders(id),
    coupon_id uuid NOT NULL REFERENCES coupons(id),
    discount_applied_minor bigint NOT NULL CHECK(discount_applied_minor >= 0),
    status varchar(50) NOT NULL DEFAULT 'applied',
    created_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE TABLE IF NOT EXISTS payments (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id uuid NOT NULL UNIQUE REFERENCES orders(id),
    payment_date timestamptz NOT NULL DEFAULT now(),
    payment_method varchar(50) NOT NULL,
    amount_minor bigint NOT NULL CHECK(amount_minor >= 0),
    status varchar(50) NOT NULL,
    transaction_id text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE TABLE IF NOT EXISTS billing_infos (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id uuid NOT NULL REFERENCES users(id),
    order_id uuid NOT NULL UNIQUE REFERENCES orders(id),
    address varchar(255) NOT NULL,
    phone varchar(30) NOT NULL,
    email varchar(254) NOT NULL,
    method varchar(50) NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE TABLE IF NOT EXISTS shipping_infos (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id uuid NOT NULL UNIQUE REFERENCES orders(id),
    address varchar(255) NOT NULL,
    method varchar(50) NOT NULL,
    shipping_cost_minor bigint NOT NULL CHECK(shipping_cost_minor >= 0),
    tracking_number text NOT NULL DEFAULT '',
    shipped_at timestamptz,
    delivered_at timestamptz,
    estimated_delivery_date timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE TABLE IF NOT EXISTS reviews (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id uuid NOT NULL REFERENCES products(id),
    user_id uuid NOT NULL REFERENCES users(id),
    rating integer NOT NULL CHECK(rating BETWEEN 1 AND 5),
    comment text NOT NULL,
    status varchar(50) NOT NULL CHECK(status IN ('pending','published','rejected')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    UNIQUE(product_id,user_id)
);
CREATE INDEX IF NOT EXISTS product_reviews_public_idx ON reviews(product_id,created_at DESC) WHERE status = 'published' AND deleted_at IS NULL;
CREATE TABLE IF NOT EXISTS shipping_reviews (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id uuid NOT NULL REFERENCES orders(id),
    user_id uuid NOT NULL REFERENCES users(id),
    rating integer NOT NULL CHECK(rating BETWEEN 1 AND 5),
    comment text NOT NULL,
    delivery_time timestamptz NOT NULL,
    status varchar(50) NOT NULL CHECK(status IN ('pending','published','rejected')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    UNIQUE(order_id,user_id)
);
CREATE TABLE IF NOT EXISTS change_logs (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    entity_type varchar(255) NOT NULL,
    entity_id uuid NOT NULL,
    field_name varchar(255),
    old_value text,
    new_value text,
    action varchar(50) NOT NULL,
    timestamp timestamptz NOT NULL DEFAULT now(),
    user_id uuid NOT NULL REFERENCES users(id),
    description text NOT NULL DEFAULT ''
);

-- Historical cart/order records may have been created with development IDs.
-- NOT VALID keeps them readable and enforces these relationships for new writes.
DO $migration$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'users'::regclass AND conname = 'users_role_fk') THEN
        ALTER TABLE users ADD CONSTRAINT users_role_fk FOREIGN KEY(role_id) REFERENCES user_roles(id) NOT VALID;
        ALTER TABLE carts ADD CONSTRAINT carts_user_fk FOREIGN KEY(user_id) REFERENCES users(id) NOT VALID;
        ALTER TABLE orders ADD CONSTRAINT orders_user_fk FOREIGN KEY(created_by) REFERENCES users(id) NOT VALID;
        ALTER TABLE cart_items ADD CONSTRAINT cart_items_product_fk FOREIGN KEY(product_id) REFERENCES products(id) NOT VALID;
        ALTER TABLE cart_items ADD CONSTRAINT cart_items_variant_fk FOREIGN KEY(product_id,variant_id) REFERENCES product_variants(product_id,id) NOT VALID;
        ALTER TABLE order_items ADD CONSTRAINT order_items_product_fk FOREIGN KEY(product_id) REFERENCES products(id) NOT VALID;
        ALTER TABLE order_items ADD CONSTRAINT order_items_variant_fk FOREIGN KEY(product_id,variant_id) REFERENCES product_variants(product_id,id) NOT VALID;
    END IF;
END
$migration$;
