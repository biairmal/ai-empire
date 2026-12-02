// Generated from openapi/empire.json by `bun run api:gen`. Do not edit by hand.
// Regenerate after the spec changes; `bun run api:check` fails when this file is stale.
export interface paths {
    "/v1/board": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * The board
         * @description Every column in display order with its cards. Needs empire:manage.
         */
        get: {
            parameters: {
                query?: never;
                header?: never;
                path?: never;
                cookie?: never;
            };
            requestBody?: never;
            responses: {
                /** @description OK */
                200: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_task_BoardResponse"];
                    };
                };
                /** @description Missing, invalid or expired token */
                401: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
                    };
                };
                /** @description No empire:manage */
                403: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
                    };
                };
                /** @description Internal error */
                500: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
                    };
                };
            };
        };
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        "internal_module_task.BoardResponse": {
            columns: components["schemas"]["internal_module_task.ColumnResponse"][];
        };
        "internal_module_task.CardResponse": {
            id: string;
            title: string;
        };
        "internal_module_task.ColumnResponse": {
            cards: components["schemas"]["internal_module_task.CardResponse"][];
            /** @enum {string} */
            key: "backlog" | "queued" | "in_progress" | "waiting_for_you" | "done";
        };
        "response.BaseResponse-any": {
            code?: string;
            data?: unknown;
            error?: unknown;
            message?: string;
            timestamp?: string;
            trace_id?: string;
        };
        "response.BaseResponse-internal_module_task_BoardResponse": {
            code?: string;
            data?: components["schemas"]["internal_module_task.BoardResponse"];
            error?: unknown;
            message?: string;
            timestamp?: string;
            trace_id?: string;
        };
    };
    responses: never;
    parameters: never;
    requestBodies: never;
    headers: never;
    pathItems: never;
}
export type $defs = Record<string, never>;
export type operations = Record<string, never>;
