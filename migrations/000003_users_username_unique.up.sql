UPDATE users
SET username = lower(trim(username))
WHERE username <> lower(trim(username));

CREATE UNIQUE INDEX idx_users_username ON users (username);