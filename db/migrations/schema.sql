create table if not exists users (
  id serial primary key,
  name text not null,
  dob date not null
);

