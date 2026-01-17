
export interface Condition {
    id: string;
    attribute: string;
    customAttribute?: string;
    operator: string;
    value: string;
    valueType: 'string' | 'number' | 'boolean' | 'list' | 'segment';
}

export interface ConditionGroup {
    id: string;
    logicOperator: 'AND' | 'OR';
    conditions: Condition[];
}

// Convert groups to CEL expression and extract segment IDs
export function groupsToCEL(groups: ConditionGroup[]): { cel: string; segmentIds: string[] } {
    if (groups.length === 0) return { cel: '', segmentIds: [] };

    const allSegmentIds: string[] = [];

    const groupExpressions = groups.map((group) => {
        if (group.conditions.length === 0) return '';

        const conditionExpressions = group.conditions.map((cond) => {
            if (cond.attribute === 'segment') {
                if (cond.value) {
                    allSegmentIds.push(cond.value);
                }
                // Segment membership is handled via segmentIds array in our backend
                return '';
            }

            const attr = cond.attribute === 'custom' ? cond.customAttribute : cond.attribute;
            if (!attr) return '';

            const isNumeric = cond.valueType === 'number';
            const isBoolean = cond.valueType === 'boolean';
            const isList = cond.valueType === 'list' || cond.operator === 'in';

            let value: string;
            if (isList) {
                // Parse comma-separated values
                const values = cond.value.split(',').map((v) => v.trim());
                if (isNumeric) {
                    value = `[${values.join(', ')}]`;
                } else {
                    value = `[${values.map((v) => `"${v}"`).join(', ')}]`;
                }
            } else if (isNumeric) {
                value = cond.value;
            } else if (isBoolean) {
                value = cond.value.toLowerCase() === 'true' ? 'true' : 'false';
            } else {
                value = `"${cond.value}"`;
            }

            // Generate CEL expression based on operator
            switch (cond.operator) {
                case 'contains':
                    return `${attr}.contains(${value})`;
                case 'startsWith':
                    return `${attr}.startsWith(${value})`;
                case 'endsWith':
                    return `${attr}.endsWith(${value})`;
                case 'in':
                    return `${attr} in ${value}`;
                default:
                    return `${attr} ${cond.operator} ${value}`;
            }
        });

        const validExpressions = conditionExpressions.filter(Boolean);
        if (validExpressions.length === 0) return '';
        if (validExpressions.length === 1) return validExpressions[0];
        return `(${validExpressions.join(` ${group.logicOperator} `)})`;
    });

    const validGroups = groupExpressions.filter(Boolean);
    const cel = validGroups.length === 0 ? '' : (validGroups.length === 1 ? validGroups[0] : validGroups.join(' AND '));

    return { cel, segmentIds: Array.from(new Set(allSegmentIds)) };
}
