import {
    Expression,
    BinaryExpression,
    UnaryExpression,
    InExpression,
    TokenType,
    Identifier,
    StringLiteral,
    NumberLiteral,
    BooleanLiteral,
    ArrayLiteral,
    FunctionCall,
} from './types';

export class Context {
    private attributes: Record<string, unknown>;

    constructor(attributes: Record<string, unknown>) {
        this.attributes = attributes;
    }

    public get(path: string[]): unknown | undefined {
        if (path.length === 0) return undefined;

        let current: any = this.attributes;
        for (const key of path) {
            if (current && typeof current === 'object' && key in current) {
                current = current[key];
            } else {
                return undefined;
            }
        }

        return current;
    }
}

export class Evaluator {
    public evaluate(expr: Expression, ctx: Context): unknown {
        switch (expr.type) {
            case 'BooleanLiteral':
                return (expr as BooleanLiteral).value;
            case 'StringLiteral':
                return (expr as StringLiteral).value;
            case 'NumberLiteral':
                return (expr as NumberLiteral).value;
            case 'ArrayLiteral':
                const arrayExpr = expr as ArrayLiteral;
                return arrayExpr.elements.map(el => this.evaluate(el, ctx));
            case 'Identifier':
                return ctx.get((expr as Identifier).path);
            case 'UnaryExpression':
                return this.evaluateUnary(expr as UnaryExpression, ctx);
            case 'BinaryExpression':
                return this.evaluateBinary(expr as BinaryExpression, ctx);
            case 'InExpression':
                return this.evaluateIn(expr as InExpression, ctx);
            case 'FunctionCall':
                return this.evaluateFunction(expr as FunctionCall, ctx);
            default:
                throw new Error(`Unknown expression type: ${expr.type}`);
        }
    }

    public evaluateBool(expr: Expression, ctx: Context): boolean {
        const result = this.evaluate(expr, ctx);
        if (typeof result === 'boolean') {
            return result;
        }
        throw new Error(`Expression did not evaluate to boolean: ${JSON.stringify(result)}`);
    }

    private evaluateUnary(expr: UnaryExpression, ctx: Context): unknown {
        const operand = this.evaluate(expr.operand, ctx);

        switch (expr.operator) {
            case TokenType.NOT:
                if (typeof operand === 'boolean') {
                    return !operand;
                }
                throw new Error(`NOT operator requires boolean operand, got ${typeof operand}`);
            default:
                throw new Error(`Unknown unary operator: ${expr.operator}`);
        }
    }

    private evaluateBinary(expr: BinaryExpression, ctx: Context): unknown {
        if (expr.operator === TokenType.AND) {
            const left = this.evaluate(expr.left, ctx);
            if (typeof left !== 'boolean') throw new Error(`AND requires boolean operands`);
            if (!left) return false;

            const right = this.evaluate(expr.right, ctx);
            if (typeof right !== 'boolean') throw new Error(`AND requires boolean operands`);
            return right;
        }

        if (expr.operator === TokenType.OR) {
            const left = this.evaluate(expr.left, ctx);
            if (typeof left !== 'boolean') throw new Error(`OR requires boolean operands`);
            if (left) return true;

            const right = this.evaluate(expr.right, ctx);
            if (typeof right !== 'boolean') throw new Error(`OR requires boolean operands`);
            return right;
        }

        const left = this.evaluate(expr.left, ctx);
        const right = this.evaluate(expr.right, ctx);

        switch (expr.operator) {
            case TokenType.EQ:
                return this.compareEqual(left, right);
            case TokenType.NEQ:
                return !this.compareEqual(left, right);
            case TokenType.GT:
                return this.compareNumeric(left, right, (a, b) => a > b);
            case TokenType.GTE:
                return this.compareNumeric(left, right, (a, b) => a >= b);
            case TokenType.LT:
                return this.compareNumeric(left, right, (a, b) => a < b);
            case TokenType.LTE:
                return this.compareNumeric(left, right, (a, b) => a <= b);
            case TokenType.CONTAINS:
                return this.stringContains(left, right);
            case TokenType.STARTSWITH:
                return this.stringStartsWith(left, right);
            case TokenType.ENDSWITH:
                return this.stringEndsWith(left, right);
            default:
                throw new Error(`Unknown binary operator: ${expr.operator}`);
        }
    }

    private evaluateIn(expr: InExpression, ctx: Context): unknown {
        const left = this.evaluate(expr.left, ctx);
        const list = this.evaluate(expr.list, ctx);

        if (!Array.isArray(list)) {
            throw new Error(`IN requires array on right side, got ${typeof list}`);
        }

        for (const item of list) {
            if (this.compareEqual(left, item)) {
                return true;
            }
        }

        return false;
    }

    private evaluateFunction(expr: FunctionCall, ctx: Context): unknown {
        switch (expr.name) {
            case 'len':
                if (expr.arguments.length !== 1) throw new Error('len() requires exactly 1 argument');
                const lenArg = this.evaluate(expr.arguments[0], ctx);
                if (typeof lenArg === 'string') return lenArg.length;
                if (Array.isArray(lenArg)) return lenArg.length;
                throw new Error(`len() requires string or array, got ${typeof lenArg}`);
            case 'lower':
                if (expr.arguments.length !== 1) throw new Error('lower() requires exactly 1 argument');
                const lowerArg = this.evaluate(expr.arguments[0], ctx);
                if (typeof lowerArg !== 'string') throw new Error(`lower() requires string, got ${typeof lowerArg}`);
                return lowerArg.toLowerCase();
            case 'upper':
                if (expr.arguments.length !== 1) throw new Error('upper() requires exactly 1 argument');
                const upperArg = this.evaluate(expr.arguments[0], ctx);
                if (typeof upperArg !== 'string') throw new Error(`upper() requires string, got ${typeof upperArg}`);
                return upperArg.toUpperCase();
            case 'percent':
                // Simplified percent (FNV-1a like hash) for demo client-side
                if (expr.arguments.length !== 1) throw new Error('percent() requires exactly 1 argument');
                const val = this.evaluate(expr.arguments[0], ctx);
                const str = String(val);
                let hash = 0; // FNV-1a 32-bit
                // offset_basis
                hash = 2166136261;
                for (let i = 0; i < str.length; i++) {
                    hash ^= str.charCodeAt(i);
                    // FNV prime
                    hash = Math.imul(hash, 16777619);
                }
                const num = hash >>> 0; // unsigned 32-bit integer
                return (num / 4294967295) * 100;
            default:
                throw new Error(`Unknown function: ${expr.name}`);
        }
    }

    private compareEqual(left: unknown, right: unknown): boolean {
        if (left === undefined && right === undefined) return true;
        if (left === null && right === null) return true;
        if (left === undefined || right === undefined) return false;
        return left === right;
    }

    private compareNumeric(left: unknown, right: unknown, cmp: (a: number, b: number) => boolean): boolean {
        if (typeof left !== 'number' || typeof right !== 'number') {
            // Gracefully fail or throw? backend throws.
            throw new Error(`Numeric comparison requires numbers`);
        }
        return cmp(left, right);
    }

    private stringContains(left: unknown, right: unknown): boolean {
        if (typeof left !== 'string' || typeof right !== 'string') {
            throw new Error('CONTAINS requires strings');
        }
        return left.includes(right);
    }

    private stringStartsWith(left: unknown, right: unknown): boolean {
        if (typeof left !== 'string' || typeof right !== 'string') {
            throw new Error('STARTSWITH requires strings');
        }
        return left.startsWith(right);
    }

    private stringEndsWith(left: unknown, right: unknown): boolean {
        if (typeof left !== 'string' || typeof right !== 'string') {
            throw new Error('ENDSWITH requires strings');
        }
        return left.endsWith(right);
    }
}
