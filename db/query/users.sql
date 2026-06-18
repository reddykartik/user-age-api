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

-- name: DeleteUser :execrows
delete from users
where id = $1;

-- name: ListUsers :many
select * from users
order by id
limit $1 offset $2;

