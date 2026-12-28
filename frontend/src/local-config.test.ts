// @vitest-environment node
import { expect, test } from 'vitest';
import config from '../vite.config';

test('development and preview listen only on loopback', () => {
  expect(config.server?.host).toBe('127.0.0.1');
  expect(config.preview?.host).toBe('127.0.0.1');
  expect(config.server?.proxy?.['/api']).toMatchObject({ target: 'http://127.0.0.1:8080' });
});
