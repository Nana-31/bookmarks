CREATE TABLE IF NOT EXISTS bookmarks(
    id SERIAL PRIMARY KEY,
    type VARCHAR NOT NULL,
    name VARCHAR UNIQUE NOT NULL,
    utility INT CHECK(utility BETWEEN 1 AND 10),
    description VARCHAR(200),
    url TEXT NOT NULL
);

CREATE INDEX first_index ON bookmarks (type, utility DESC);