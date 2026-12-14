DELETE FROM rc_general WHERE rc = '00';

ALTER TABLE rc_feature RENAME CONSTRAINT rc_feature_pkey TO error_feature_pkey;
ALTER TABLE rc_general RENAME CONSTRAINT rc_general_pkey TO error_general_pkey;
ALTER TABLE rc_feature RENAME TO error_feature;
ALTER TABLE rc_general RENAME TO error_general;
