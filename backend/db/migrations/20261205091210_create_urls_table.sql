-- migrate:up
create table urls(
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(16) UNIQUE,
    long_url TEXT NOT NULL,
    created_at TIMESTAMP not null DEFAULT now()
)

-- migrate:down
drop Table urls
