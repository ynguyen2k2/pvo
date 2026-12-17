-- Candidate additive seed, not applied. Convert to reviewed Goose migration in M0.
BEGIN;
SET LOCAL search_path = pvo, public;
INSERT INTO language (id, code, label) VALUES ('ddff1728-aa81-521a-8686-919cb2c1c264', 'ja', 'Japanese');
INSERT INTO language (id, code, label) VALUES ('486b0058-644f-5fb4-b853-e2ed90e6b866', 'vi', 'Vietnamese');
COMMIT;
