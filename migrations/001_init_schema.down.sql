-- DDD-Sandbox-Monitor Database Schema
-- Rollback migration: Drop all tables

DROP TABLE IF EXISTS reports;
DROP TABLE IF EXISTS simulation_logs;
DROP TABLE IF EXISTS alerts;
DROP TABLE IF EXISTS ddd_records;
DROP TABLE IF EXISTS drugs;
DROP TABLE IF EXISTS departments;