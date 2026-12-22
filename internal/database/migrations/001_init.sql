CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    username      VARCHAR(50)  NOT NULL UNIQUE,
    password_hash TEXT         NOT NULL,
    full_name     VARCHAR(150) NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE documents (
    id         BIGSERIAL PRIMARY KEY,
    title      VARCHAR(200) NOT NULL,
    content    TEXT         NOT NULL DEFAULT '',
    status     VARCHAR(20)  NOT NULL DEFAULT 'draft'
               CHECK (status IN ('draft', 'in_review', 'approved', 'rejected')),
    author_id  BIGINT       NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE approval_steps (
    id          BIGSERIAL PRIMARY KEY,
    document_id BIGINT      NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    approver_id BIGINT      NOT NULL REFERENCES users(id),
    step_order  INTEGER     NOT NULL CHECK (step_order > 0),
    decision    VARCHAR(20) NOT NULL DEFAULT 'pending'
                CHECK (decision IN ('pending', 'approved', 'rejected')),
    comment     TEXT        NOT NULL DEFAULT '',
    decided_at  TIMESTAMPTZ,
    UNIQUE (document_id, approver_id),
    UNIQUE (document_id, step_order)
);

CREATE INDEX idx_documents_author ON documents(author_id);
CREATE INDEX idx_steps_approver ON approval_steps(approver_id);
