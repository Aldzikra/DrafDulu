CREATE TABLE drafts (
    id          UUID PRIMARY KEY,
    mode        TEXT NOT NULL,
    formality   TEXT NOT NULL,
    input_len   INT  NOT NULL,
    latency_ms  INT  NOT NULL,
    model       TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE feedback (
    id          BIGSERIAL PRIMARY KEY,
    draft_id    UUID REFERENCES drafts(id) ON DELETE SET NULL,
    rating      SMALLINT NOT NULL CHECK (rating IN (-1, 1)),
    copied      BOOLEAN NOT NULL DEFAULT false,
    input_text  TEXT,
    output_text TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name VARCHAR(35) NOT NULL,
    email VARCHAR(50) NOT NULL UNIQUE,
    password TEXT NOT NULL,
    jenjang VARCHAR(30) NOT NULL CHECK (
        jenjang IN (
            'SMA / SMK / MA',
            'Mahasiswa D3 / D4',
            'Mahasiswa S1',
            'Pascasarjana'
        )
    ),
    sekolah VARCHAR(60),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);