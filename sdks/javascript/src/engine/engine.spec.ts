import { describe, it, expect } from 'vitest';
import { Engine } from './index';
import specs from '../../../../tests/spec/compliance.json';

describe('Engine Compliance', () => {
    const engine = new Engine();

    specs.tests.forEach((test) => {
        it(test.name, () => {
            const result = engine.evaluate(test.condition, test.attributes);
            expect(result).toBe(test.expected);
        });
    });
});
