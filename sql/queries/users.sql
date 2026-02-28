-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, name)
VALUES (
    $1,
    $2,
    $3,
    $4
)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users
WHERE name = $1;

-- name: DeleteAll :exec
DELETE  FROM users;


-- name: GetUsers :many
SELECT * FROM users;

-- name: AddFeed :one
INSERT INTO feeds(
id,
created_at,
updated_at,
name,
url,
user_id
) VALUES (
$1,
$2,
$3,
$4,
$5,
$6
)
RETURNING *;

-- name: GetUserIdByName :one
SELECT id FROM users
WHERE name = $1;

-- name: GetUserNameByID :one
SELECT name FROM users
WHERE id = $1;

-- name: GetFeeds :many
SELECT * FROM feeds;

-- name: CreateFeedFollow :many
WITH inserted_feed_follow AS(
    INSERT INTO feed_follows (
        id,
        created_at,
        updated_at,
        user_id,
        feed_id
    ) VALUES(
        $1,
        $2,
        $3,
        $4,
        $5
    )
    RETURNING *
)
SELECT
    inserted_feed_follow.*,
    feeds.name AS feed_name,
    users.name AS user_name
FROM inserted_feed_follow
INNER JOIN feeds ON inserted_feed_follow.feed_id = feeds.id
INNER JOIN users ON inserted_feed_follow.user_id = users.id;

-- name: GetFeedByURL :one
SELECT id,name,user_id
FROM feeds
WHERE url=$1;

-- name: GetFeedFollowsForUser :many
SELECT 
    ff.id,ff.created_at,ff.updated_at,ff.user_id,ff.feed_id,
    feeds.name AS feed_name,
    users.name AS user_name
FROM feed_follows ff
INNER JOIN feeds on ff.feed_id = feeds.id
INNER JOIN users on ff.user_id = users.id
WHERE ff.user_id = $1
ORDER BY ff.created_at;

-- name: UnfollowFeed :exec
DELETE FROM feed_follows
WHERE user_id = $1 AND feed_id = $2;

-- name: MarkFeedFetched :exec
UPDATE feeds
SET last_fetched_at = $1
WHERE id = $2;

-- name: GetNextfeedtofetch :many
SELECT * FROM feeds
WHERE last_fetched_at IS NULL
ORDER BY created_at
LIMIT 1;

-- name: CreatePost :one
INSERT INTO posts(
id,
created_at,
updated_at,
title,
url,
description,
published_at,
feed_id
) VALUES (
$1,
$2,
$3,
$4,
$5,
$6,
$7,
$8
)
ON CONFLICT (url) DO NOTHING
RETURNING *;


-- name: GetPostsForUser :many
SELECT posts.* FROM posts
JOIN feed_follows ON posts.feed_id = feed_follows.feed_id
WHERE feed_follows.user_id = $1
ORDER BY posts.published_at DESC
LIMIT $2;
