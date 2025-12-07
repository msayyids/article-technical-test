create table if not exists articles (
    id serial primary key ,
    author_id int references authors(id),
    title text not null ,
    body text not null ,
    created_at timestamp not null default now()
);