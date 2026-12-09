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
         * @description Every column in display order with its cards, newest first, cancelled tasks left out. Columns:
         *     in_progress holds running, checking, reviewing and pr_open; waiting_for_you holds
         *     awaiting_merge, blocked and failed. Needs empire:manage.
         */
        get: {
            parameters: {
                query?: {
                    /** @description Only this project's tasks */
                    project_id?: string;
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
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_task_BoardResponse"];
                    };
                };
                /** @description project_id is not a UUID (meta.fields) */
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
    "/v1/credentials": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List credentials
         * @description Every credential, by project. Values are never returned. Needs empire:manage.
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
                        "application/json": components["schemas"]["response.BaseResponse-array_internal_module_credential_CredentialResponse"];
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
         * Store a credential
         * @description Encrypts and stores a GitHub token, model API key or subscription token for a project or a client
         *     (a subscription: a project with no client, or no scope for the whole tenant). A GitHub token replaces
         *     the one it had. The value is never returned: only its last four characters and expiry. Audited.
         *     Needs empire:manage.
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
                    "application/json": components["schemas"]["internal_module_credential.StoreRequest"];
                };
            };
            responses: {
                /** @description Replaced the earlier GitHub token */
                200: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_credential_CredentialResponse"];
                    };
                };
                /** @description Created */
                201: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_credential_CredentialResponse"];
                    };
                };
                /** @description Invalid body, unknown project or client, bad scope */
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
    "/v1/repositories": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List a project's repositories
         * @description Every repository of one project, by clone URL. Needs empire:manage.
         */
        get: {
            parameters: {
                query: {
                    /** @description Project ID */
                    project_id: string;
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
                        "application/json": components["schemas"]["response.BaseResponse-array_internal_module_project_RepositoryResponse"];
                    };
                };
                /** @description Missing or malformed project_id */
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
         * Add a repository
         * @description Adds a GitHub repository to a project after an access check: a smart-HTTP info/refs request
         *     with the project's GitHub token. A failed check is 400 ACCESS_CHECK_FAILED with the reason in
         *     meta.fields.clone_url, and nothing is stored. Audited. Needs empire:manage.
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
                    "application/json": components["schemas"]["internal_module_project.CreateRepositoryRequest"];
                };
            };
            responses: {
                /** @description Created */
                201: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_project_RepositoryResponse"];
                    };
                };
                /** @description Validation error, unknown project, ACCESS_CHECK_FAILED */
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
    "/v1/tasks": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Create a task
         * @description Creates a task in the backlog, or queued when the project starts tasks automatically.
         *     The repository must belong to the project. priority defaults to normal. Audited. Needs empire:manage.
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
                    "application/json": components["schemas"]["internal_module_task.CreateTaskRequest"];
                };
            };
            responses: {
                /** @description Created */
                201: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_task_TaskResponse"];
                    };
                };
                /** @description Invalid body, validation error or repository not in project */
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
    "/v1/tasks/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Get a task
         * @description One task with the owner actions allowed now. Needs empire:manage.
         */
        get: {
            parameters: {
                query?: never;
                header?: never;
                path: {
                    /** @description Task ID */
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
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_task_TaskResponse"];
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
                /** @description No such task */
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
        patch?: never;
        trace?: never;
    };
    "/v1/tasks/{id}/audit": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * A task's audit log
         * @description Every change recorded about the task, oldest first, with actor and time. Rows cannot be altered.
         *     Needs empire:manage.
         */
        get: {
            parameters: {
                query?: never;
                header?: never;
                path: {
                    /** @description Task ID */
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
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_task_AuditResponse"];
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
                /** @description No such task */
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
        patch?: never;
        trace?: never;
    };
    "/v1/tasks/{id}/cancel": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Cancel a task
         * @description Cancels any task that is not done or already cancelled. Audited. Needs empire:manage.
         */
        post: {
            parameters: {
                query?: never;
                header?: never;
                path: {
                    /** @description Task ID */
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
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_task_TaskResponse"];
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
                /** @description No such task */
                404: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
                    };
                };
                /** @description ILLEGAL_TRANSITION: the task is done or cancelled */
                409: {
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
    "/v1/tasks/{id}/start": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Start a task
         * @description Moves a backlog task, held by an agent, to queued. Audited. Needs empire:manage.
         */
        post: {
            parameters: {
                query?: never;
                header?: never;
                path: {
                    /** @description Task ID */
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
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_task_TaskResponse"];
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
                /** @description No such task */
                404: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
                    };
                };
                /** @description ILLEGAL_TRANSITION: the task is not startable */
                409: {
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
    "/v1/tasks/{id}/unstart": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Move a task back
         * @description Moves a queued task back to the backlog. Audited. Needs empire:manage.
         */
        post: {
            parameters: {
                query?: never;
                header?: never;
                path: {
                    /** @description Task ID */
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
                        "application/json": components["schemas"]["response.BaseResponse-internal_module_task_TaskResponse"];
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
                /** @description No such task */
                404: {
                    headers: {
                        [name: string]: unknown;
                    };
                    content: {
                        "application/json": components["schemas"]["response.BaseResponse-any"];
                    };
                };
                /** @description ILLEGAL_TRANSITION: the task is not queued */
                409: {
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
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        "internal_module_credential.CredentialResponse": {
            client_id?: string;
            created_at: string;
            expires_at?: string;
            id: string;
            /** @enum {string} */
            kind: "github_token" | "model_subscription" | "model_api_key";
            last4: string;
            project_id?: string;
            updated_at: string;
            version: number;
        };
        "internal_module_credential.StoreRequest": {
            client_id?: string;
            expires_at?: string;
            /** @enum {string} */
            kind: "github_token" | "model_subscription" | "model_api_key";
            project_id?: string;
            value: string;
        };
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
        "internal_module_project.CreateRepositoryRequest": {
            check_command?: string;
            clone_url: string;
            default_branch: string;
            project_id: string;
            /** @enum {string} */
            stack: "go-service" | "nextjs-web";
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
            model_credential_id?: string;
            name: string;
            /** @enum {string} */
            start_mode: "automatic" | "manual";
            updated_at: string;
            version: number;
        };
        "internal_module_project.RepositoryResponse": {
            check_command?: string;
            clone_url: string;
            created_at: string;
            default_branch: string;
            id: string;
            project_id: string;
            /** @enum {string} */
            stack: "go-service" | "nextjs-web";
            updated_at: string;
            version: number;
        };
        "internal_module_project.UpdateProjectRequest": {
            max_attempts?: number;
            merge_approval_required?: boolean;
            /**
             * @description ModelCredentialID sets the default model credential: the project's own, its
             *     client's, or for a project with no client a tenant subscription.
             */
            model_credential_id?: string;
            name?: string;
            /** @enum {string} */
            start_mode?: "automatic" | "manual";
        };
        "internal_module_task.AuditEventResponse": {
            action: string;
            actor_id: string;
            /** @enum {string} */
            actor_kind: "owner" | "machine" | "server";
            created_at: string;
            data: {
                [key: string]: unknown;
            };
        };
        "internal_module_task.AuditResponse": {
            items: components["schemas"]["internal_module_task.AuditEventResponse"][];
        };
        "internal_module_task.BoardResponse": {
            columns: components["schemas"]["internal_module_task.ColumnResponse"][];
        };
        "internal_module_task.CardResponse": {
            actions: ("start" | "unstart" | "cancel")[];
            created_at: string;
            /** @enum {string} */
            held_by: "agent" | "owner";
            id: string;
            /** @enum {string} */
            priority: "low" | "normal" | "high";
            project_id: string;
            project_name: string;
            repository: string;
            /** @enum {string} */
            status: "backlog" | "queued" | "running" | "checking" | "reviewing" | "pr_open" | "awaiting_merge" | "blocked" | "failed" | "done" | "cancelled";
            title: string;
        };
        "internal_module_task.ColumnResponse": {
            cards: components["schemas"]["internal_module_task.CardResponse"][];
            /** @enum {string} */
            key: "backlog" | "queued" | "in_progress" | "waiting_for_you" | "done";
        };
        "internal_module_task.CreateTaskRequest": {
            /** @description Brief is plain text: shown as text, never as HTML. */
            brief: string;
            /** @enum {string} */
            priority?: "low" | "normal" | "high";
            project_id: string;
            repository_id: string;
            title: string;
        };
        "internal_module_task.TaskResponse": {
            actions: ("start" | "unstart" | "cancel")[];
            brief: string;
            created_at: string;
            /** @enum {string} */
            held_by: "agent" | "owner";
            id: string;
            /** @enum {string} */
            priority: "low" | "normal" | "high";
            project_id: string;
            repository_id: string;
            /** @enum {string} */
            status: "backlog" | "queued" | "running" | "checking" | "reviewing" | "pr_open" | "awaiting_merge" | "blocked" | "failed" | "done" | "cancelled";
            title: string;
            updated_at: string;
            version: number;
        };
        "response.BaseResponse-any": {
            code?: string;
            data?: unknown;
            error?: unknown;
            message?: string;
            timestamp?: string;
            trace_id?: string;
        };
        "response.BaseResponse-array_internal_module_credential_CredentialResponse": {
            code?: string;
            data?: components["schemas"]["internal_module_credential.CredentialResponse"][];
            error?: unknown;
            message?: string;
            timestamp?: string;
            trace_id?: string;
        };
        "response.BaseResponse-array_internal_module_project_RepositoryResponse": {
            code?: string;
            data?: components["schemas"]["internal_module_project.RepositoryResponse"][];
            error?: unknown;
            message?: string;
            timestamp?: string;
            trace_id?: string;
        };
        "response.BaseResponse-internal_module_credential_CredentialResponse": {
            code?: string;
            data?: components["schemas"]["internal_module_credential.CredentialResponse"];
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
        "response.BaseResponse-internal_module_project_RepositoryResponse": {
            code?: string;
            data?: components["schemas"]["internal_module_project.RepositoryResponse"];
            error?: unknown;
            message?: string;
            timestamp?: string;
            trace_id?: string;
        };
        "response.BaseResponse-internal_module_task_AuditResponse": {
            code?: string;
            data?: components["schemas"]["internal_module_task.AuditResponse"];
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
        "response.BaseResponse-internal_module_task_TaskResponse": {
            code?: string;
            data?: components["schemas"]["internal_module_task.TaskResponse"];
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
