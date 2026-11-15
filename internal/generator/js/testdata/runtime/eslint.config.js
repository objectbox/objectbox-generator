// ESLint configuration for the generated JS bindings and model files; used by TestLint (jslint_test.go).
// Catches e.g. undefined identifiers (wrong enum references, missing imports) and unused variables or imports.
import js from '@eslint/js';

export default [
    js.configs.recommended,
    {
        languageOptions: {
            // The ObjectBox JS runtime supports Node >= 18, which supports ES2022.
            ecmaVersion: 2022,
            sourceType: 'module',
        },
        linterOptions: {
            reportUnusedDisableDirectives: 'error',
        },
    },
];
