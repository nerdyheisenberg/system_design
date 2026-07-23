#!/usr/bin/env python3
"""
============================================================
Python Test Framework Examples — Cohesity/Veritas Style
JD Requirement: "Comfortable using Test framework in Python"

Demonstrates:
  1. pytest basics (unit tests)
  2. Fixtures and parameterization
  3. Mocking external services
  4. API integration testing
  5. Test organization patterns

Run: pytest -v python_test_examples.py
============================================================
"""

import pytest
import json
import time
from unittest.mock import Mock, patch, MagicMock
from dataclasses import dataclass
from enum import Enum
from typing import Optional, Dict, List


# ============================================================
# System Under Test: Backup Service Components
# ============================================================

class BackupStatus(Enum):
    QUEUED = "queued"
    RUNNING = "running"
    COMPLETED = "completed"
    FAILED = "failed"


@dataclass
class BackupJob:
    job_id: str
    source: str
    destination: str
    status: BackupStatus = BackupStatus.QUEUED
    bytes_transferred: int = 0
    total_bytes: int = 0
    error: Optional[str] = None


class BackupService:
    """Simulates a backup service with dependency on storage and notification."""

    def __init__(self, storage_client, notification_client):
        self.storage = storage_client
        self.notifier = notification_client
        self.jobs: Dict[str, BackupJob] = {}

    def create_job(self, source: str, destination: str) -> BackupJob:
        if not source or not destination:
            raise ValueError("source and destination are required")

        job_id = f"backup-{len(self.jobs) + 1}"
        job = BackupJob(
            job_id=job_id,
            source=source,
            destination=destination,
            total_bytes=self.storage.get_size(source),
        )
        self.jobs[job_id] = job
        return job

    def run_job(self, job_id: str) -> BackupJob:
        job = self.jobs.get(job_id)
        if not job:
            raise KeyError(f"Job {job_id} not found")

        job.status = BackupStatus.RUNNING

        try:
            data = self.storage.read(job.source)
            self.storage.write(job.destination, data)
            job.bytes_transferred = len(data)
            job.status = BackupStatus.COMPLETED
            self.notifier.send(f"Backup {job_id} completed successfully")
        except Exception as e:
            job.status = BackupStatus.FAILED
            job.error = str(e)
            self.notifier.send(f"Backup {job_id} failed: {e}")

        return job

    def get_job(self, job_id: str) -> Optional[BackupJob]:
        return self.jobs.get(job_id)

    def list_jobs(self, status: Optional[BackupStatus] = None) -> List[BackupJob]:
        if status:
            return [j for j in self.jobs.values() if j.status == status]
        return list(self.jobs.values())


class DedupEngine:
    """Deduplication engine that hashes data chunks."""

    def __init__(self, chunk_size: int = 4096):
        self.chunk_size = chunk_size
        self.index: Dict[str, int] = {}  # hash → reference count

    def deduplicate(self, data: bytes) -> tuple:
        """Returns (unique_chunks, duplicate_chunks, dedup_ratio)"""
        import hashlib

        chunks = [data[i:i + self.chunk_size]
                  for i in range(0, len(data), self.chunk_size)]

        unique = 0
        duplicate = 0

        for chunk in chunks:
            chunk_hash = hashlib.sha256(chunk).hexdigest()
            if chunk_hash in self.index:
                self.index[chunk_hash] += 1
                duplicate += 1
            else:
                self.index[chunk_hash] = 1
                unique += 1

        total = unique + duplicate
        ratio = total / unique if unique > 0 else 1.0
        return unique, duplicate, ratio


class RateLimiter:
    """Token bucket rate limiter."""

    def __init__(self, capacity: int, refill_rate: float):
        self.capacity = capacity
        self.refill_rate = refill_rate
        self.tokens = float(capacity)
        self.last_refill = time.time()

    def allow(self) -> bool:
        now = time.time()
        elapsed = now - self.last_refill
        self.tokens = min(self.capacity, self.tokens + elapsed * self.refill_rate)
        self.last_refill = now

        if self.tokens >= 1:
            self.tokens -= 1
            return True
        return False


# ============================================================
# TESTS: Basic Unit Tests
# ============================================================

class TestBackupJob:
    """Basic unit tests for BackupJob dataclass."""

    def test_default_status(self):
        job = BackupJob(job_id="test-1", source="/data", destination="/backup")
        assert job.status == BackupStatus.QUEUED

    def test_job_fields(self):
        job = BackupJob(
            job_id="test-2",
            source="/data/db.sql",
            destination="s3://backup/db.sql",
            total_bytes=1024 * 1024,
        )
        assert job.source == "/data/db.sql"
        assert job.total_bytes == 1024 * 1024
        assert job.error is None


# ============================================================
# TESTS: Using Fixtures
# ============================================================

@pytest.fixture
def mock_storage():
    """Fixture: Creates a mock storage client."""
    storage = Mock()
    storage.get_size.return_value = 1024 * 1024  # 1MB
    storage.read.return_value = b"x" * (1024 * 1024)
    storage.write.return_value = None
    return storage


@pytest.fixture
def mock_notifier():
    """Fixture: Creates a mock notification client."""
    return Mock()


@pytest.fixture
def backup_service(mock_storage, mock_notifier):
    """Fixture: Creates a BackupService with mocked dependencies."""
    return BackupService(mock_storage, mock_notifier)


class TestBackupService:
    """Tests for BackupService using fixtures and mocking."""

    def test_create_job(self, backup_service):
        job = backup_service.create_job("/data/source", "s3://dest")
        assert job.job_id == "backup-1"
        assert job.status == BackupStatus.QUEUED
        assert job.total_bytes == 1024 * 1024

    def test_create_job_validates_input(self, backup_service):
        with pytest.raises(ValueError, match="source and destination"):
            backup_service.create_job("", "/dest")

    def test_run_job_success(self, backup_service, mock_storage, mock_notifier):
        job = backup_service.create_job("/data/source", "s3://dest")
        result = backup_service.run_job(job.job_id)

        assert result.status == BackupStatus.COMPLETED
        assert result.bytes_transferred == 1024 * 1024
        mock_storage.read.assert_called_once_with("/data/source")
        mock_storage.write.assert_called_once()
        mock_notifier.send.assert_called_once_with(
            f"Backup {job.job_id} completed successfully"
        )

    def test_run_job_failure(self, backup_service, mock_storage, mock_notifier):
        mock_storage.read.side_effect = ConnectionError("Storage unreachable")
        job = backup_service.create_job("/data/source", "s3://dest")
        result = backup_service.run_job(job.job_id)

        assert result.status == BackupStatus.FAILED
        assert "Storage unreachable" in result.error
        mock_notifier.send.assert_called_once()

    def test_run_nonexistent_job(self, backup_service):
        with pytest.raises(KeyError, match="not found"):
            backup_service.run_job("fake-id")

    def test_list_jobs_filter(self, backup_service):
        backup_service.create_job("/data/a", "s3://a")
        backup_service.create_job("/data/b", "s3://b")

        # Run first job
        backup_service.run_job("backup-1")

        completed = backup_service.list_jobs(BackupStatus.COMPLETED)
        queued = backup_service.list_jobs(BackupStatus.QUEUED)

        assert len(completed) == 1
        assert len(queued) == 1


# ============================================================
# TESTS: Parameterized Tests
# ============================================================

class TestDedupEngine:
    """Parameterized tests for deduplication engine."""

    @pytest.fixture
    def dedup(self):
        return DedupEngine(chunk_size=16)

    def test_all_unique_data(self, dedup):
        # Each 16-byte chunk is different
        data = bytes(range(256)) * 2  # 512 bytes, all different chunks
        unique, duplicate, ratio = dedup.deduplicate(data)
        assert unique > 0
        assert ratio >= 1.0

    def test_all_duplicate_data(self, dedup):
        # Same 16-byte pattern repeated
        pattern = b"AAAAAAAAAAAAAAAA"  # 16 bytes
        data = pattern * 100  # 100 identical chunks
        unique, duplicate, ratio = dedup.deduplicate(data)
        assert unique == 1
        assert duplicate == 99
        assert ratio == 100.0  # 100:1 dedup ratio!

    @pytest.mark.parametrize("chunk_size,expected_min_ratio", [
        (8, 1.0),
        (16, 1.0),
        (64, 1.0),
        (4096, 1.0),
    ])
    def test_various_chunk_sizes(self, chunk_size, expected_min_ratio):
        engine = DedupEngine(chunk_size=chunk_size)
        data = b"\x00" * (chunk_size * 10)  # 10 identical chunks
        unique, duplicate, ratio = engine.deduplicate(data)
        assert ratio >= expected_min_ratio

    @pytest.mark.parametrize("data,expected_unique", [
        (b"", 0),
        (b"A" * 16, 1),
        (b"A" * 32, 1),       # 2 identical chunks
        (b"A" * 16 + b"B" * 16, 2),  # 2 different chunks
    ])
    def test_edge_cases(self, data, expected_unique):
        engine = DedupEngine(chunk_size=16)
        unique, _, _ = engine.deduplicate(data)
        assert unique == expected_unique


# ============================================================
# TESTS: Rate Limiter
# ============================================================

class TestRateLimiter:
    """Tests for token bucket rate limiter."""

    def test_allows_within_capacity(self):
        limiter = RateLimiter(capacity=5, refill_rate=1.0)
        # Should allow first 5 requests
        results = [limiter.allow() for _ in range(5)]
        assert all(results)

    def test_rejects_over_capacity(self):
        limiter = RateLimiter(capacity=3, refill_rate=0.0)  # No refill
        for _ in range(3):
            assert limiter.allow() is True
        assert limiter.allow() is False  # 4th request rejected

    def test_refill_after_wait(self):
        limiter = RateLimiter(capacity=2, refill_rate=100.0)  # Fast refill
        # Exhaust tokens
        limiter.allow()
        limiter.allow()
        # Wait for refill
        time.sleep(0.05)  # 50ms → should refill ~5 tokens
        assert limiter.allow() is True


# ============================================================
# TESTS: Async / Integration Style
# ============================================================

class TestBackupIntegration:
    """Integration-style tests for the full backup workflow."""

    @pytest.fixture
    def full_service(self):
        storage = Mock()
        storage.get_size.return_value = 5 * 1024 * 1024  # 5MB
        storage.read.return_value = b"backup_data" * 1024
        storage.write.return_value = None
        notifier = Mock()
        return BackupService(storage, notifier)

    def test_full_backup_workflow(self, full_service):
        """Test the complete happy-path backup flow."""
        # 1. Create job
        job = full_service.create_job("/data/production", "s3://backup/prod")
        assert job.status == BackupStatus.QUEUED

        # 2. Run job
        result = full_service.run_job(job.job_id)
        assert result.status == BackupStatus.COMPLETED

        # 3. Verify job is retrievable
        retrieved = full_service.get_job(job.job_id)
        assert retrieved.status == BackupStatus.COMPLETED
        assert retrieved.bytes_transferred > 0

    def test_multiple_concurrent_jobs(self, full_service):
        """Test creating and running multiple jobs."""
        jobs = []
        for i in range(5):
            job = full_service.create_job(f"/data/vol{i}", f"s3://backup/vol{i}")
            jobs.append(job)

        # Run all jobs
        for job in jobs:
            full_service.run_job(job.job_id)

        completed = full_service.list_jobs(BackupStatus.COMPLETED)
        assert len(completed) == 5

    def test_partial_failure_resilience(self, full_service):
        """Test that one failed job doesn't affect others."""
        # Create 3 jobs
        job1 = full_service.create_job("/data/a", "s3://a")
        job2 = full_service.create_job("/data/b", "s3://b")
        job3 = full_service.create_job("/data/c", "s3://c")

        # Make job2 fail
        original_read = full_service.storage.read
        call_count = [0]
        def selective_fail(path):
            call_count[0] += 1
            if call_count[0] == 2:
                raise IOError("Disk error on volume B")
            return original_read(path)
        full_service.storage.read = selective_fail

        full_service.run_job(job1.job_id)
        full_service.run_job(job2.job_id)
        full_service.run_job(job3.job_id)

        assert full_service.get_job(job1.job_id).status == BackupStatus.COMPLETED
        assert full_service.get_job(job2.job_id).status == BackupStatus.FAILED
        assert full_service.get_job(job3.job_id).status == BackupStatus.COMPLETED


# ============================================================
# Run with: pytest -v python_test_examples.py
# Or:       python -m pytest -v python_test_examples.py
# ============================================================

if __name__ == "__main__":
    pytest.main([__file__, "-v", "--tb=short"])
