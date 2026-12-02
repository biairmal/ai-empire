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
    "/v1/clients": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List clients
         * @description One page of clients. Sortable: name, created_at, updated_at; default name. Needs empire:manage.
         */
        get: {
            parameters: {
                query?: {
                    /** @description Page, 1-based */
                    page?: number;
                    /** @description Page size, max 100 */
                    size?: number;
                    /** @description field,ASC|DESC; repeatable */
                    sort?: string[];
                };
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
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_project_ClientPageResponse"];
                    };
                };
                /** @description Unknown key, bad page, size or sort */
                400: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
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
        /**
         * Create a client
         * @description Creates a client. Audited. Needs empire:manage.
         */
        post: {
            parameters: {
                query?: never;
                header?: never;
                path?: never;
                cookie?: never;
            };
            /** @description Request body */
            requestBody: {
                content: {
                    "application/json": components["schemas"]["internal_module_project.ClientRequest"];
                };
            };
            responses: {
                /** @description Created */
                201: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_project_ClientResponse"];
                    };
                };
                /** @description Invalid body or validation error (meta.fields) */
                400: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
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
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/clients/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Get a client
         * @description One client. Needs empire:manage.
         */
        get: {
            parameters: {
                query?: never;
                header?: never;
                path: {
                    /** @description Client ID */
                    id: string;
                };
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
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_project_ClientResponse"];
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
                /** @description No such client */
                404: {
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
        /**
         * Rename a client
         * @description If-Match carries the version read last; a stale one is 409. The same name again changes
         *     nothing. Audited. Needs empire:manage.
         */
        patch: {
            parameters: {
                query?: never;
                header: {
                    /** @description Version, e.g. \ */
                    "If-Match": string;
                };
                path: {
                    /** @description Client ID */
                    id: string;
                };
                cookie?: never;
            };
            /** @description New name */
            requestBody: {
                content: {
                    "application/json": components["schemas"]["internal_module_project.ClientRequest"];
                };
            };
            responses: {
                /** @description OK */
                200: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_project_ClientResponse"];
                    };
                };
                /** @description Invalid body or validation error (meta.fields) */
                400: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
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
                /** @description No such client */
                404: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
                    };
                };
                /** @description VERSION_CONFLICT */
                409: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
                    };
                };
                /** @description No If-Match */
                428: {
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
        trace?: never;
    };
    "/v1/projects": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List projects
         * @description One page of projects. Sortable: name, created_at, updated_at; default name. Needs empire:manage.
         */
        get: {
            parameters: {
                query?: {
                    /** @description Page, 1-based */
                    page?: number;
                    /** @description Page size, max 100 */
                    size?: number;
                    /** @description field,ASC|DESC; repeatable */
                    sort?: string[];
                };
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
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_project_ProjectPageResponse"];
                    };
                };
                /** @description Unknown key, bad page, size or sort */
                400: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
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
        /**
         * Create a project
         * @description Creates a project, personal without client_id. Defaults: manual start, merges need approval,
         *     max_attempts 3 (1 to 100). Audited. Needs empire:manage.
         */
        post: {
            parameters: {
                query?: never;
                header?: never;
                path?: never;
                cookie?: never;
            };
            /** @description Request body */
            requestBody: {
                content: {
                    "application/json": components["schemas"]["internal_module_project.CreateProjectRequest"];
                };
            };
            responses: {
                /** @description Created */
                201: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_project_ProjectResponse"];
                    };
                };
                /** @description Invalid body, validation error or unknown client (meta.fields) */
                400: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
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
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/projects/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Get a project
         * @description One project. Needs empire:manage.
         */
        get: {
            parameters: {
                query?: never;
                header?: never;
                path: {
                    /** @description Project ID */
                    id: string;
                };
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
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_project_ProjectResponse"];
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
                /** @description No such project */
                404: {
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
        /**
         * Update a project
         * @description Changes the fields sent; the client cannot change. If-Match carries the version read last; a
         *     stale one is 409. Fields that already hold the value sent are not written; a body that
         *     changes nothing returns the project unchanged. max_attempts is 1 to 100. Audited. Needs empire:manage.
         */
        patch: {
            parameters: {
                query?: never;
                header: {
                    /** @description Version, e.g. \ */
                    "If-Match": string;
                };
                path: {
                    /** @description Project ID */
                    id: string;
                };
                cookie?: never;
            };
            /** @description Fields to change */
            requestBody: {
                content: {
                    "application/json": components["schemas"]["internal_module_project.UpdateProjectRequest"];
                };
            };
            responses: {
                /** @description OK */
                200: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_project_ProjectResponse"];
                    };
                };
                /** @description Invalid body or validation error (meta.fields) */
                400: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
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
                /** @description No such project */
                404: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
                    };
                };
                /** @description VERSION_CONFLICT */
                409: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
                    };
                };
                /** @description No If-Match */
                428: {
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
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        "internal_module_project.ClientPageResponse": {
            has_next?: boolean;
            has_prev?: boolean;
            items?: components["schemas"]["internal_module_project.ClientResponse"][];
            page?: number;
            size?: number;
            total?: number;
            total_pages?: number;
        };
        "internal_module_project.ClientRequest": {
            name: string;
        };
        "internal_module_project.ClientResponse": {
            created_at: string;
            id: string;
            name: string;
            updated_at: string;
            version: number;
        };
        "internal_module_project.CreateProjectRequest": {
            client_id?: string;
            max_attempts?: number;
            merge_approval_required?: boolean;
            name: string;
            /** @enum {string} */
            start_mode?: "automatic" | "manual";
        };
        "internal_module_project.ProjectPageResponse": {
            has_next?: boolean;
            has_prev?: boolean;
            items?: components["schemas"]["internal_module_project.ProjectResponse"][];
            page?: number;
            size?: number;
            total?: number;
            total_pages?: number;
        };
        "internal_module_project.ProjectResponse": {
            client_id?: string;
            created_at: string;
            id: string;
            max_attempts: number;
            merge_approval_required: boolean;
            name: string;
            /** @enum {string} */
            start_mode: "automatic" | "manual";
            updated_at: string;
            version: number;
        };
        "internal_module_project.UpdateProjectRequest": {
            max_attempts?: number;
            merge_approval_required?: boolean;
            name?: string;
            /** @enum {string} */
            start_mode?: "automatic" | "manual";
        };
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
        "response.BaseResponse-internal_module_project_ClientPageResponse": {
            code?: string;
            data?: components["schemas"]["internal_module_project.ClientPageResponse"];
            error?: unknown;
            message?: string;
            timestamp?: string;
            trace_id?: string;
        };
        "response.BaseResponse-internal_module_project_ClientResponse": {
            code?: string;
            data?: components["schemas"]["internal_module_project.ClientResponse"];
            error?: unknown;
            message?: string;
            timestamp?: string;
            trace_id?: string;
        };
        "response.BaseResponse-internal_module_project_ProjectPageResponse": {
            code?: string;
            data?: components["schemas"]["internal_module_project.ProjectPageResponse"];
            error?: unknown;
            message?: string;
            timestamp?: string;
            trace_id?: string;
        };
        "response.BaseResponse-internal_module_project_ProjectResponse": {
            code?: string;
            data?: components["schemas"]["internal_module_project.ProjectResponse"];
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
