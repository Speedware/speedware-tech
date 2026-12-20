ALTER TABLE posts ADD COLUMN cover text NOT NULL DEFAULT '';

UPDATE posts SET cover = '/image/blog/rustdesk-server.jpg' WHERE slug = 'rustdesk-server';
