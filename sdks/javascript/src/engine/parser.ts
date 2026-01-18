import {
    TokenType,
    Token,
    Expression,
    BinaryExpression,
    UnaryExpression,
    Identifier,
    StringLiteral,
    NumberLiteral,
    BooleanLiteral,
    ArrayLiteral,
    InExpression,
    FunctionCall,
} from './types';
import { Lexer } from './lexer';

enum Precedence {
    LOWEST = 1,
    OR,
    AND,
    NOT,
    COMPARE, // ==, !=, <, >, <=, >=
    STRING_OP, // IN, CONTAINS, STARTSWITH, ENDSWITH
    PRIMARY,
}

export class Parser {
    private lexer: Lexer;
    private curToken: Token;
    private peekToken: Token;
    private errors: string[] = [];

    constructor(lexer: Lexer) {
        this.lexer = lexer;
        // Read two tokens to initialize curToken and peekToken
        this.curToken = this.lexer.nextToken();
        this.peekToken = this.lexer.nextToken();
    }

    public getErrors(): string[] {
        return this.errors;
    }

    public parse(): Expression | null {
        const expr = this.parseExpression(Precedence.LOWEST);

        // After parsing expression, should be at end (or just before EOF if nextToken was called within parseExpression)
        if (this.peekToken.type === TokenType.EOF) {
            this.nextToken();
        }

        if (this.curToken.type !== TokenType.EOF) {
            if (this.curToken.literal) {
                this.addError(`unexpected token: ${this.curToken.literal}`);
            }
        }

        return expr;
    }

    private nextToken(): void {
        this.curToken = this.peekToken;
        this.peekToken = this.lexer.nextToken();
    }

    private addError(msg: string): void {
        this.errors.push(`line ${this.curToken.line}, column ${this.curToken.column}: ${msg}`);
    }

    private getPrecedence(type: TokenType): number {
        switch (type) {
            case TokenType.OR:
                return Precedence.OR;
            case TokenType.AND:
                return Precedence.AND;
            case TokenType.EQ:
            case TokenType.NEQ:
            case TokenType.GT:
            case TokenType.GTE:
            case TokenType.LT:
            case TokenType.LTE:
                return Precedence.COMPARE;
            case TokenType.IN:
            case TokenType.CONTAINS:
            case TokenType.STARTSWITH:
            case TokenType.ENDSWITH:
                return Precedence.STRING_OP;
            default:
                return Precedence.LOWEST;
        }
    }

    private parseExpression(precedence: number): Expression | null {
        let left: Expression | null = null;

        switch (this.curToken.type) {
            case TokenType.NOT:
                left = this.parseUnaryExpression();
                break;
            case TokenType.LPAREN:
                left = this.parseGroupedExpression();
                break;
            case TokenType.IDENT:
                left = this.parseIdentifierOrFunction();
                break;
            case TokenType.STRING:
                left = this.parseStringLiteral();
                break;
            case TokenType.NUMBER:
                left = this.parseNumberLiteral();
                break;
            case TokenType.TRUE:
            case TokenType.FALSE:
                left = this.parseBooleanLiteral();
                break;
            case TokenType.LBRACKET:
                left = this.parseArrayLiteral();
                break;
            default:
                this.addError(`unexpected token: ${this.curToken.literal}`);
                return null;
        }

        while (
            this.peekToken.type !== TokenType.EOF &&
            precedence < this.getPrecedence(this.peekToken.type)
        ) {
            if (!left) return null;

            switch (this.peekToken.type) {
                case TokenType.AND:
                case TokenType.OR:
                case TokenType.EQ:
                case TokenType.NEQ:
                case TokenType.GT:
                case TokenType.GTE:
                case TokenType.LT:
                case TokenType.LTE:
                case TokenType.CONTAINS:
                case TokenType.STARTSWITH:
                case TokenType.ENDSWITH:
                    this.nextToken();
                    left = this.parseBinaryExpression(left);
                    break;
                case TokenType.IN:
                    this.nextToken();
                    left = this.parseInExpression(left);
                    break;
                default:
                    return left;
            }
        }

        return left;
    }

    private parseUnaryExpression(): UnaryExpression | null {
        const operator = this.curToken.type;
        this.nextToken();
        const operand = this.parseExpression(Precedence.NOT);

        if (!operand) return null;

        return {
            type: 'UnaryExpression',
            operator,
            operand
        };
    }

    private parseBinaryExpression(left: Expression): BinaryExpression | null {
        const operator = this.curToken.type;
        const precedence = this.getPrecedence(this.curToken.type);

        this.nextToken();
        const right = this.parseExpression(precedence);

        if (!right) return null;

        return {
            type: 'BinaryExpression',
            left,
            operator,
            right
        };
    }

    private parseInExpression(left: Expression): InExpression | null {
        this.nextToken(); // move to next token

        if (this.curToken.type !== TokenType.LBRACKET) {
            this.addError(`expected '[' after IN, got ${this.curToken.literal}`);
            return null;
        }

        const list = this.parseArrayLiteral();
        if (!list) return null;

        return {
            type: 'InExpression',
            left,
            list
        };
    }

    private parseGroupedExpression(): Expression | null {
        this.nextToken(); // skip (
        const expr = this.parseExpression(Precedence.LOWEST);

        if (this.peekToken.type !== TokenType.RPAREN) {
            this.addError(`expected ')', got ${this.peekToken.literal}`);
            return null;
        }
        this.nextToken(); // consume )
        return expr;
    }

    private parseIdentifierOrFunction(): Expression | null {
        const name = this.curToken.literal;

        // Check for function call
        if (this.peekToken.type === TokenType.LPAREN) {
            return this.parseFunctionCall(name);
        }

        // Otherwise identifier
        const parts: string[] = [name];

        while (this.peekToken.type === TokenType.DOT) {
            this.nextToken(); // consume .
            this.nextToken(); // consume next part
            parts.push(this.curToken.literal);
        }

        return {
            type: 'Identifier',
            path: parts
        };
    }

    private parseFunctionCall(name: string): FunctionCall | null {
        this.nextToken(); // move to (
        // this.nextToken(); // skip ( - logic handled below?

        const args: Expression[] = [];

        this.nextToken(); // skip (

        if (this.curToken.type === TokenType.RPAREN) {
            return { type: 'FunctionCall', name, arguments: [] };
        }

        const first = this.parseExpression(Precedence.LOWEST);
        if (first) args.push(first);

        while (this.peekToken.type === TokenType.COMMA) {
            this.nextToken(); // move to ,
            this.nextToken(); // move to next expr
            const next = this.parseExpression(Precedence.LOWEST);
            if (next) args.push(next);
        }

        if (this.peekToken.type !== TokenType.RPAREN) {
            this.addError(`expected ')', got ${this.peekToken.literal}`);
            return null;
        }
        this.nextToken(); // consume )

        return {
            type: 'FunctionCall',
            name,
            arguments: args
        };
    }

    private parseStringLiteral(): StringLiteral {
        return {
            type: 'StringLiteral',
            value: this.curToken.literal
        };
    }

    private parseNumberLiteral(): NumberLiteral {
        return {
            type: 'NumberLiteral',
            value: parseFloat(this.curToken.literal)
        };
    }

    private parseBooleanLiteral(): BooleanLiteral {
        return {
            type: 'BooleanLiteral',
            value: this.curToken.type === TokenType.TRUE
        };
    }

    private parseArrayLiteral(): ArrayLiteral | null {
        const elements: Expression[] = [];

        this.nextToken(); // move past [

        if (this.curToken.type === TokenType.RBRACKET) {
            return { type: 'ArrayLiteral', elements: [] };
        }

        const first = this.parseExpression(Precedence.LOWEST);
        if (first) elements.push(first);

        while (this.peekToken.type === TokenType.COMMA) {
            this.nextToken(); // move to ,
            this.nextToken(); // move to next expr
            const next = this.parseExpression(Precedence.LOWEST);
            if (next) elements.push(next);
        }

        if (this.peekToken.type !== TokenType.RBRACKET) {
            this.addError(`expected ']', got ${this.peekToken.literal}`);
            return null;
        }

        this.nextToken(); // consume ]

        return {
            type: 'ArrayLiteral',
            elements
        };
    }
}
