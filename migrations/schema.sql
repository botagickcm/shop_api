create table if not exists users(
id varchar(50) PRIMARY KEY,
email varchar(100)  unique NOT NULL,
password_hash varchar(255) NOT NULL,
name varchar(50) NOT NULL,
surname varchar(50) NOT NULL,
phone varchar(20),
role VARCHAR(20) DEFAULT 'user',
is_active bool DEFAULT TRUE,
created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP

);

create table if not exists items (
    id varchar(50) PRIMARY KEY,
    name varchar(50) NOT NULL,
    price decimal(10,2) NOT NULL
);