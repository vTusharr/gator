
-- +goose Up

CREATE TABLE users(
    id UUID PRIMARY KEY NOT NULL,
    created_at   timestamp default current_timestamp NOT NULL,
    updated_at timestamp NOT NULL,
    name text NOT NULL UNIQUE

);

CREATE TABLE feeds(

    id UUID PRIMARY KEY NOT NULL,
    name text NOT NULL,
    url text NOT NULL,
    created_at timestamp NOT NULL,
    updated_at timestamp NOT NULL,    
    user_id UUID NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id)
    ON DELETE CASCADE,
    last_fetched_at timestamp  NULL
    
);

CREATE TABLE feed_follows(
    id UUID PRIMARY KEY NOT NULL,
    created_at   timestamp  NOT NULL,
    updated_at timestamp NOT NULL,
    user_id UUID NOT NULL,
    FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE CASCADE,
    feed_id UUID NOT NULL ,
    FOREIGN KEY (feed_id) 
    REFERENCES feeds(id)
    ON DELETE CASCADE ,
    UNIQUE (user_id,feed_id)

);

CREATE TABLE posts(
    id UUID PRIMARY KEY NOT NULL,
    created_at   timestamp default current_timestamp NOT NULL,
    updated_at timestamp NOT NULL,
    title text NOT NULL,
    url text NOT NULL UNIQUE,
    description text NOT NULL,
    published_at timestamp NOT NULL,
    feed_id UUID NOT NULL,
    FOREIGN KEY (feed_id) 
    REFERENCES feeds(id)
    ON DELETE CASCADE
    
);


-- +goose Down
DROP TABLE feed_follows;
DROP TABLE feeds;
DROP TABLE users;
DROP table posts;


