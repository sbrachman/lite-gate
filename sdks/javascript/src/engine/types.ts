export enum TokenType {
    ILLEGAL = 'ILLEGAL',
    EOF = 'EOF',

    // Identifiers and literals
    IDENT = 'IDENT',
    STRING = 'STRING',
    NUMBER = 'NUMBER',
    TRUE = 'TRUE',
    FALSE = 'FALSE',

    // Operators
    AND = 'AND',
    OR = 'OR',
    NOT = 'NOT',

    // Comparison operators
    EQ = '==',
    NEQ = '!=',
    GT = '>',
    GTE = '>=',
    LT = '<',
    LTE = '<=',

    // String operators
    IN = 'IN',
    CONTAINS = 'CONTAINS',
    STARTSWITH = 'STARTSWITH',
    ENDSWITH = 'ENDSWITH',

    // Delimiters
    LPAREN = '(',
    RPAREN = ')',
    LBRACKET = '[',
    RBRACKET = ']',
    COMMA = ',',
    DOT = '.',
}

export interface Token {
    type: TokenType;
    literal: string;
    line: number;
    column: number;
}

export interface Node {
    type: string;
}

export interface Expression extends Node { }

export interface Identifier extends Expression {
    type: 'Identifier';
    path: string[];
}

export interface StringLiteral extends Expression {
    type: 'StringLiteral';
    value: string;
}

export interface NumberLiteral extends Expression {
    type: 'NumberLiteral';
    value: number;
}

export interface BooleanLiteral extends Expression {
    type: 'BooleanLiteral';
    value: boolean;
}

export interface ArrayLiteral extends Expression {
    type: 'ArrayLiteral';
    elements: Expression[];
}

export interface UnaryExpression extends Expression {
    type: 'UnaryExpression';
    operator: TokenType;
    operand: Expression;
}

export interface BinaryExpression extends Expression {
    type: 'BinaryExpression';
    left: Expression;
    operator: TokenType;
    right: Expression;
}

export interface InExpression extends Expression {
    type: 'InExpression';
    left: Expression;
    list: ArrayLiteral;
}

export interface FunctionCall extends Expression {
    type: 'FunctionCall';
    name: string;
    arguments: Expression[];
}
