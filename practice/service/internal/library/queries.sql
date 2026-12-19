-- name: Topics :many
SELECT DISTINCT unnest(topics)::text AS topic FROM exercises WHERE active AND kind='coding' AND NOT sheet_only ORDER BY topic;

-- name: Figure :one
SELECT png FROM figures WHERE digest=$1;

-- name: Companies :many
SELECT DISTINCT company FROM observations ORDER BY company;
