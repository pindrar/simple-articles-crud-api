-- Migration: 001_create_posts_table
-- Run once against your MySQL 8.0+ database before starting the server.

CREATE TABLE IF NOT EXISTS posts (
    id           INT          NOT NULL AUTO_INCREMENT,
    title        VARCHAR(200) NOT NULL,
    content      TEXT         NOT NULL,
    category     VARCHAR(100) NOT NULL,
    created_date TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_date TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    status       VARCHAR(100) NOT NULL,
    PRIMARY KEY (id),
    CONSTRAINT chk_status CHECK (status IN ('Publish', 'Draft', 'Trash'))
);
