-- Migration 002: create articles table
-- Direction: UP
CREATE TABLE IF NOT EXISTS articles (
    id           INT           NOT NULL AUTO_INCREMENT PRIMARY KEY,
    source_name  VARCHAR(255)  NOT NULL DEFAULT '',
    author       VARCHAR(255)  NOT NULL DEFAULT '',
    title        VARCHAR(512)  NOT NULL,
    description  TEXT          NOT NULL DEFAULT '',
    url          VARCHAR(1024) NOT NULL UNIQUE,
    image_url    VARCHAR(1024) NOT NULL DEFAULT '',
    published_at DATETIME      NOT NULL,
    content      TEXT          NOT NULL DEFAULT '',
    language     VARCHAR(10)   NOT NULL DEFAULT 'en',
    keywords     VARCHAR(512)  NOT NULL DEFAULT '',
    fetched_at   DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,

    INDEX idx_published_at (published_at),
    INDEX idx_language     (language),
    FULLTEXT INDEX idx_title_desc (title, description)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
