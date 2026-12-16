-- +goose Up
-- Operational-only addition, not a change to the 29 linguistic tables.
-- A controlled restore must advance this to the NEXT whole UTC second and
-- revoke all sessions before reopening writes. Restore command remains gated.
ALTER TABLE pvo_ops.owner_account ADD COLUMN restore_epoch timestamptz NOT NULL DEFAULT '1970-01-01 00:00:00+00';
