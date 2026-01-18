import { TokenType, Token } from './types';

export class Lexer {
    private input: string;
    private pos = 0; // current position in input (current char)
    private readPos = 0; // current reading position (after current char)
    private ch = ''; // current char under examination
    private line = 1;
    private column = 0;

    constructor(input: string) {
        this.input = input;
        this.readChar();
    }

    public nextToken(): Token {
        this.skipWhitespace();

        const token: Token = {
            type: TokenType.ILLEGAL,
            literal: '',
            line: this.line,
            column: this.column,
        };

        switch (this.ch) {
            case '(':
                token.type = TokenType.LPAREN;
                token.literal = '(';
                break;
            case ')':
                token.type = TokenType.RPAREN;
                token.literal = ')';
                break;
            case '[':
                token.type = TokenType.LBRACKET;
                token.literal = '[';
                break;
            case ']':
                token.type = TokenType.RBRACKET;
                token.literal = ']';
                break;
            case ',':
                token.type = TokenType.COMMA;
                token.literal = ',';
                break;
            case '.':
                token.type = TokenType.DOT;
                token.literal = '.';
                break;
            case '=':
                if (this.peekChar() === '=') {
                    const ch = this.ch;
                    this.readChar();
                    token.type = TokenType.EQ;
                    token.literal = ch + this.ch;
                } else {
                    token.type = TokenType.ILLEGAL;
                    token.literal = this.ch;
                }
                break;
            case '!':
                if (this.peekChar() === '=') {
                    const ch = this.ch;
                    this.readChar();
                    token.type = TokenType.NEQ;
                    token.literal = ch + this.ch;
                } else {
                    token.type = TokenType.NOT;
                    token.literal = '!';
                }
                break;
            case '>':
                if (this.peekChar() === '=') {
                    const ch = this.ch;
                    this.readChar();
                    token.type = TokenType.GTE;
                    token.literal = ch + this.ch;
                } else {
                    token.type = TokenType.GT;
                    token.literal = '>';
                }
                break;
            case '<':
                if (this.peekChar() === '=') {
                    const ch = this.ch;
                    this.readChar();
                    token.type = TokenType.LTE;
                    token.literal = ch + this.ch;
                } else {
                    token.type = TokenType.LT;
                    token.literal = '<';
                }
                break;
            case '&':
                if (this.peekChar() === '&') {
                    const ch = this.ch;
                    this.readChar();
                    token.type = TokenType.AND;
                    token.literal = ch + this.ch;
                } else {
                    token.type = TokenType.ILLEGAL;
                    token.literal = this.ch;
                }
                break;
            case '|':
                if (this.peekChar() === '|') {
                    const ch = this.ch;
                    this.readChar();
                    token.type = TokenType.OR;
                    token.literal = ch + this.ch;
                } else {
                    token.type = TokenType.ILLEGAL;
                    token.literal = this.ch;
                }
                break;
            case '"':
            case "'":
                token.type = TokenType.STRING;
                token.literal = this.readString(this.ch);
                break;
            case '':
                token.type = TokenType.EOF;
                token.literal = '';
                break;
            default:
                if (this.isLetter(this.ch)) {
                    token.literal = this.readIdentifier();
                    token.type = this.lookupKeyword(token.literal);
                    return token; // Early return as readIdentifier advanced pos
                } else if (this.isDigit(this.ch) || (this.ch === '-' && this.isDigit(this.peekChar()))) {
                    token.type = TokenType.NUMBER;
                    token.literal = this.readNumber();
                    return token; // Early return
                } else {
                    token.type = TokenType.ILLEGAL;
                    token.literal = this.ch;
                }
        }

        this.readChar();
        return token;
    }

    private readChar(): void {
        if (this.readPos >= this.input.length) {
            this.ch = '';
        } else {
            this.ch = this.input[this.readPos];
        }
        this.pos = this.readPos;
        this.readPos++;
        this.column++;
    }

    private peekChar(): string {
        if (this.readPos >= this.input.length) {
            return '';
        }
        return this.input[this.readPos];
    }

    private readIdentifier(): string {
        const position = this.pos;
        while (this.isLetter(this.ch) || this.isDigit(this.ch) || this.ch === '_') {
            this.readChar();
        }
        return this.input.slice(position, this.pos);
    }

    private readNumber(): string {
        const position = this.pos;

        // Handle negative
        if (this.ch === '-') {
            this.readChar();
        }

        while (this.isDigit(this.ch)) {
            this.readChar();
        }

        if (this.ch === '.' && this.isDigit(this.peekChar())) {
            this.readChar();
            while (this.isDigit(this.ch)) {
                this.readChar();
            }
        }

        return this.input.slice(position, this.pos);
    }

    private readString(quote: string): string {
        this.readChar(); // Skip opening quote
        const position = this.pos;

        while (this.ch !== quote && this.ch !== '') {
            if (this.ch === '\\' && this.peekChar() === quote) {
                this.readChar(); // Skip backslash
            }
            this.readChar();
        }

        // pos is currently at the closing quote
        const str = this.input.slice(position, this.pos);
        // Don't advance past quote yet, main loop does it
        return str;
    }

    private skipWhitespace(): void {
        while ([' ', '\t', '\n', '\r'].includes(this.ch)) {
            if (this.ch === '\n') {
                this.line++;
                this.column = 0;
            }
            this.readChar();
        }
    }

    private isLetter(ch: string): boolean {
        return /[a-zA-Z_]/.test(ch);
    }

    private isDigit(ch: string): boolean {
        return /[0-9]/.test(ch);
    }

    private lookupKeyword(ident: string): TokenType {
        const keywords: Record<string, TokenType> = {
            'AND': TokenType.AND,
            'OR': TokenType.OR,
            'NOT': TokenType.NOT,
            'IN': TokenType.IN,
            'CONTAINS': TokenType.CONTAINS,
            'STARTSWITH': TokenType.STARTSWITH,
            'ENDSWITH': TokenType.ENDSWITH,
            'true': TokenType.TRUE,
            'false': TokenType.FALSE,
        };

        const upper = ident.toUpperCase();
        // Special handling for true/false which are case-insensitive but usually lower
        if (ident.toLowerCase() === 'true') return TokenType.TRUE;
        if (ident.toLowerCase() === 'false') return TokenType.FALSE;

        if (keywords[upper]) {
            return keywords[upper];
        }

        return TokenType.IDENT;
    }
}
