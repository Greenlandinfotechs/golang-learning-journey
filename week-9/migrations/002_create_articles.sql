CREATE TABLE IF NOT EXISTS articles (
    id           INT AUTO_INCREMENT PRIMARY KEY,
    source_name  VARCHAR(255) NOT NULL,
    author       VARCHAR(255),
    title        VARCHAR(512) NOT NULL,
    description  TEXT,
    url          VARCHAR(1024) NOT NULL,
    image_url    VARCHAR(1024),
    published_at DATETIME     NOT NULL,
    content      TEXT,
    language     VARCHAR(10),
    keywords     VARCHAR(255),
    fetched_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uq_articles_url (url(255))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
