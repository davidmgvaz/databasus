-- +goose Up
-- The table takes the prefix of the module that owns it. Its rows are the recorded history behind the
-- dashboard's forecast, so they move with it.
-- +goose StatementBegin
ALTER TABLE storage_usage_samples
    RENAME TO storages_space_samples;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE storages_space_samples
    RENAME CONSTRAINT storage_usage_samples_pkey TO storages_space_samples_pkey;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE storages_space_samples
    RENAME CONSTRAINT fk_storage_usage_samples_storage_id TO fk_storages_space_samples_storage_id;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE storages_space_samples
    RENAME CONSTRAINT uq_storage_usage_samples_storage_id_sampled_on TO uq_storages_space_samples_storage_id_sampled_on;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER INDEX idx_storage_usage_samples_storage_id_sampled_at
    RENAME TO idx_storages_space_samples_storage_id_sampled_at;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER INDEX idx_storages_space_samples_storage_id_sampled_at
    RENAME TO idx_storage_usage_samples_storage_id_sampled_at;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE storages_space_samples
    RENAME CONSTRAINT uq_storages_space_samples_storage_id_sampled_on TO uq_storage_usage_samples_storage_id_sampled_on;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE storages_space_samples
    RENAME CONSTRAINT fk_storages_space_samples_storage_id TO fk_storage_usage_samples_storage_id;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE storages_space_samples
    RENAME CONSTRAINT storages_space_samples_pkey TO storage_usage_samples_pkey;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE storages_space_samples
    RENAME TO storage_usage_samples;
-- +goose StatementEnd
