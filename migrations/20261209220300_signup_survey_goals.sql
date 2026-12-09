-- +goose Up
UPDATE signup_survey_responses
SET main_goal = 'other', main_goal_other_text = 'Moving from another tool'
WHERE main_goal = 'migrating';
