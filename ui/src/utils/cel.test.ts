
import { describe, it, expect } from 'vitest';
import { groupsToCEL, ConditionGroup } from './cel';

describe('groupsToCEL', () => {
    it('should generate simple equals string condition', () => {
        const groups: ConditionGroup[] = [{
            id: '1',
            logicOperator: 'AND',
            conditions: [{
                id: 'c1',
                attribute: 'user.country',
                operator: '==',
                value: 'US',
                valueType: 'string'
            }]
        }];
        expect(groupsToCEL(groups).cel).toBe('user.country == "US"');
    });

    it('should generate method calls for string operators', () => {
        const groups: ConditionGroup[] = [{
            id: '1',
            logicOperator: 'AND',
            conditions: [
                {
                    id: 'c1',
                    attribute: 'user.email',
                    operator: 'endsWith',
                    value: '@example.com',
                    valueType: 'string'
                },
                {
                    id: 'c2',
                    attribute: 'user.name',
                    operator: 'startsWith',
                    value: 'John',
                    valueType: 'string'
                },
                {
                    id: 'c3',
                    attribute: 'user.bio',
                    operator: 'contains',
                    value: 'dev',
                    valueType: 'string'
                }
            ]
        }];
        // Logic operator is AND for the group
        expect(groupsToCEL(groups).cel).toBe('(user.email.endsWith("@example.com") AND user.name.startsWith("John") AND user.bio.contains("dev"))');
    });

    it('should handle simple boolean conditions', () => {
        const groups: ConditionGroup[] = [{
            id: '1',
            logicOperator: 'AND',
            conditions: [{
                id: 'c1',
                attribute: 'user.premium',
                operator: '==',
                value: 'true',
                valueType: 'boolean'
            }]
        }];
        expect(groupsToCEL(groups).cel).toBe('user.premium == true');
    });

    it('should handle numeric conditions', () => {
        const groups: ConditionGroup[] = [{
            id: '1',
            logicOperator: 'AND',
            conditions: [{
                id: 'c1',
                attribute: 'user.age',
                operator: '>=',
                value: '18',
                valueType: 'number'
            }]
        }];
        expect(groupsToCEL(groups).cel).toBe('user.age >= 18');
    });

    it('should handle nested logic (OR within group, AND between groups)', () => {
        const groups: ConditionGroup[] = [
            {
                id: 'g1',
                logicOperator: 'OR',
                conditions: [
                    {
                        id: 'c1',
                        attribute: 'user.country',
                        operator: '==',
                        value: 'US',
                        valueType: 'string'
                    },
                    {
                        id: 'c2',
                        attribute: 'user.country',
                        operator: '==',
                        value: 'UK',
                        valueType: 'string'
                    }
                ]
            },
            {
                id: 'g2',
                logicOperator: 'AND',
                conditions: [
                    {
                        id: 'c3',
                        attribute: 'user.age',
                        operator: '>=',
                        value: '18',
                        valueType: 'number'
                    }
                ]
            }
        ];

        // (country == US OR country == UK) AND age >= 18
        expect(groupsToCEL(groups).cel).toBe('(user.country == "US" OR user.country == "UK") AND user.age >= 18');
    });

    it('should handle IN operator for strings', () => {
        const groups: ConditionGroup[] = [{
            id: '1',
            logicOperator: 'AND',
            conditions: [{
                id: 'c1',
                attribute: 'user.role',
                operator: 'in',
                value: 'admin, editor',
                valueType: 'string'
            }]
        }];
        expect(groupsToCEL(groups).cel).toBe('user.role in ["admin", "editor"]');
    });

    it('should handle IN operator for numbers', () => {
        const groups: ConditionGroup[] = [{
            id: '1',
            logicOperator: 'AND',
            conditions: [{
                id: 'c1',
                attribute: 'user.level',
                operator: 'in',
                value: '1, 2, 3',
                valueType: 'number'
            }]
        }];
        expect(groupsToCEL(groups).cel).toBe('user.level in [1, 2, 3]');
    });

    it('should ignore incomplete conditions', () => {
        // Actually testing empty attribute logic:
        const groups2: ConditionGroup[] = [{
            id: '1',
            logicOperator: 'AND',
            conditions: [
                {
                    id: 'c1',
                    attribute: '', // Empty attribute
                    operator: '==',
                    value: 'US',
                    valueType: 'string'
                }
            ]
        }];
        expect(groupsToCEL(groups2).cel).toBe('');
    });
});
