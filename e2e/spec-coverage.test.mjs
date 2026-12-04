import test from 'node:test';
import assert from 'node:assert/strict';
import { checkCoverage } from './spec-coverage.mjs';

test('accepts complete scenario coverage', () => {
  assert.deepEqual(checkCoverage('## [SD-001]\n## [SD-002]', 'test [SD-001] test [SD-002]'), []);
});

test('reports missing and unknown IDs', () => {
  assert.deepEqual(checkCoverage('[SD-001]\n[SD-002]', 'test [SD-001] test [SD-999]'), [
    'missing E2E coverage for scenario: SD-002',
    'unknown scenario ID in E2E annotations: SD-999',
  ]);
});

test('reports duplicate IDs in the spec', () => {
  assert.deepEqual(checkCoverage('[SD-001]\n[SD-001]', 'test [SD-001]'), [
    'duplicate scenario ID in spec: SD-001',
  ]);
});

test('reports duplicate IDs in E2E annotations', () => {
  assert.deepEqual(checkCoverage('[SD-001]', 'test [SD-001][SD-001]'), [
    'duplicate scenario ID in E2E annotations: SD-001',
  ]);
});
