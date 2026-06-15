-- name: GetUser :one
select * from users
where id = $1;

-- name: CreateUser :one
insert into users (name, dob)
values ($1, $2)
returning *;

-- name: UpdateUser :one
update users
set (name, dob) = ($2, $3)
where id = $1
returning *;

-- name: DeleteUser :one
delete from users
where id = $1
returning *;

-- name: ListUsers :many
select * from users;

