-- Create the users database if it doesn't exist
SELECT 'CREATE DATABASE users' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'aycom-db')\gexec
SELECT 'CREATE DATABASE threads' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'aycom-db')\gexec
SELECT 'CREATE DATABASE communities' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'aycom-db')\gexec
SELECT 'CREATE DATABASE messages' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'aycom-db')\gexec