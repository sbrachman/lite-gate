import { Lexer } from './lexer';
import { Parser } from './parser';
import { Evaluator, Context } from './evaluator';

export class Engine {
    private evaluator: Evaluator;

    constructor() {
        this.evaluator = new Evaluator();
    }

    public evaluate(expression: string, attributes: Record<string, unknown>): boolean {
        const lexer = new Lexer(expression);
        const parser = new Parser(lexer);
        const ast = parser.parse();

        if (parser.getErrors().length > 0) {
            throw new Error(`Parse error: ${parser.getErrors().join(', ')}`);
        }

        if (!ast) {
            throw new Error('Parse returned no AST');
        }

        const ctx = new Context(attributes);
        return this.evaluator.evaluateBool(ast, ctx);
    }
}
