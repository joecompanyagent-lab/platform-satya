-- PostgreSQL Initial Migration Down Script for Platform Satya
DROP TABLE IF EXISTS checkin_logs CASCADE;
DROP TABLE IF EXISTS tickets CASCADE;
DROP TABLE IF EXISTS attendees CASCADE;
DROP TABLE IF EXISTS ticket_tiers CASCADE;
DROP TABLE IF EXISTS events CASCADE;
DROP TABLE IF EXISTS user_accounts CASCADE;
