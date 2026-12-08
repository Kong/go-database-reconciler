//go:build integration

package integration

// Expected plugin update diffs for Kong >= 3.16, where openid-connect gained
// protected_resource_metadata and rate-limiting-advanced gained custom_key.
const (
	expectedOutputPluginUpdateChangedNewFieldsOpenIdConnect316x = `updating plugin openid-connect (global)  {
   "config": {
     "anonymous": null,
     "audience": null,
     "audience_claim": [
       "aud"
     ],
     "audience_required": null,
     "auth_methods": [
       "password",
       "client_credentials",
       "authorization_code",
       "bearer",
       "introspection",
       "userinfo",
       "kong_oauth2",
       "refresh_token",
       "session"
     ],
     "authenticated_groups_claim": null,
     "authorization_cookie_domain": null,
     "authorization_cookie_http_only": true,
     "authorization_cookie_name": "authorization",
     "authorization_cookie_path": "/",
     "authorization_cookie_same_site": "Default",
     "authorization_cookie_secure": null,
     "authorization_endpoint": null,
     "authorization_query_args_client": null,
     "authorization_query_args_names": null,
     "authorization_query_args_values": null,
     "authorization_rolling_timeout": 600,
     "bearer_token_cookie_name": null,
     "bearer_token_header_name": null,
     "bearer_token_param_type": [
       "header",
       "query",
       "body"
     ],
     "by_username_ignore_case": false,
     "cache_introspection": true,
     "cache_token_exchange": true,
     "cache_tokens": true,
     "cache_tokens_salt": "5CjRldqVE1mQtsunhqKGAAA4U3big9Xc",
     "cache_ttl": 3600,
     "cache_ttl_max": null,
     "cache_ttl_min": null,
     "cache_ttl_neg": null,
     "cache_ttl_resurrect": null,
     "cache_user_info": true,
     "claims_forbidden": null,
     "client_alg": null,
     "client_arg": "client_id",
     "client_auth": null,
     "client_credentials_param_type": [
       "header",
       "query",
       "body"
     ],
     "client_id": null,
     "client_jwk": null,
     "client_secret": null,
     "cluster_cache_items": [
       "introspection"
     ],
     "cluster_cache_redis": {
       "cloud_authentication": null,
       "cluster_max_redirections": 5,
       "cluster_nodes": null,
       "connect_timeout": 2000,
       "connection_is_proxied": false,
       "database": 0,
       "host": "127.0.0.1",
       "keepalive_backlog": null,
       "keepalive_pool_size": 256,
       "password": null,
       "port": 6379,
       "read_timeout": 2000,
       "send_timeout": 2000,
       "sentinel_master": null,
       "sentinel_nodes": null,
       "sentinel_password": null,
       "sentinel_role": null,
       "sentinel_username": null,
       "server_name": null,
       "ssl": false,
       "ssl_verify": true,
       "username": null
     },
     "cluster_cache_strategy": "off",
     "consumer_by": [
       "username",
       "custom_id"
     ],
     "consumer_claims": null,
     "consumer_groups_claim": null,
     "consumer_groups_optional": false,
     "consumer_optional": false,
     "credential_claim": [
       "sub"
     ],
     "disable_session": null,
     "discovery_headers_names": null,
     "discovery_headers_values": null,
     "display_errors": false,
     "domains": null,
     "downstream_access_token_header": null,
     "downstream_access_token_jwk_header": null,
     "downstream_headers": null,
     "downstream_headers_claims": null,
     "downstream_headers_names": null,
     "downstream_id_token_header": null,
     "downstream_id_token_jwk_header": null,
     "downstream_introspection_header": null,
     "downstream_introspection_jwt_header": null,
     "downstream_refresh_token_header": null,
     "downstream_session_id_header": null,
     "downstream_user_info_header": null,
     "downstream_user_info_jwt_header": null,
     "dpop_proof_lifetime": 300,
     "dpop_use_nonce": false,
     "enable_hs_signatures": false,
     "end_session_endpoint": null,
     "expose_error_code": true,
     "extra_jwks_uris": null,
     "forbidden_destroy_session": true,
     "forbidden_error_message": "Forbidden",
     "forbidden_redirect_uri": null,
     "groups_claim": [
       "groups"
     ],
     "groups_required": null,
     "hide_credentials": true,
     "http_proxy": null,
     "http_proxy_authorization": null,
     "http_version": 1.1,
     "https_proxy": null,
     "https_proxy_authorization": null,
     "id_token_param_name": null,
     "id_token_param_type": [
       "header",
       "query",
       "body"
     ],
     "ignore_signature": [
     ],
     "introspect_jwt_tokens": false,
     "introspection_accept": "application/json",
     "introspection_check_active": true,
     "introspection_endpoint": null,
     "introspection_endpoint_auth_method": null,
     "introspection_headers_client": null,
     "introspection_headers_names": null,
     "introspection_headers_values": null,
     "introspection_hint": "access_token",
     "introspection_post_args_client": null,
     "introspection_post_args_client_headers": null,
     "introspection_post_args_names": null,
     "introspection_post_args_values": null,
     "introspection_token_param_name": "token",
     "issuer": "https://accounts.google.test/.well-known/openid-configuration",
     "issuers_allowed": null,
     "jwks_endpoint": null,
     "jwt_session_claim": "sid",
     "jwt_session_cookie": null,
     "keepalive": true,
     "leeway": 0,
     "login_action": "upstream",
     "login_methods": [
       "authorization_code"
     ],
     "login_redirect_mode": "fragment",
     "login_redirect_uri": null,
     "login_tokens": [
       "id_token"
     ],
     "logout_methods": [
       "POST",
       "DELETE"
     ],
     "logout_post_arg": null,
     "logout_query_arg": null,
     "logout_redirect_uri": null,
     "logout_revoke": false,
     "logout_revoke_access_token": true,
     "logout_revoke_refresh_token": true,
     "logout_uri_suffix": null,
     "max_age": null,
     "mtls_introspection_endpoint": null,
     "mtls_revocation_endpoint": null,
     "mtls_token_endpoint": null,
     "no_proxy": null,
     "password_param_type": [
       "header",
       "query",
       "body"
     ],
     "preserve_query_args": false,
     "principals": {
       "directory": "default",
       "enabled": false,
       "error_on_miss": true,
       "match_consumer": true,
       "match_consumer_groups": true,
       "principal_by": null,
       "principal_claim": null
     },
     "proof_of_possession_auth_methods_validation": true,
     "proof_of_possession_dpop": "off",
     "proof_of_possession_mtls": "off",
     "proof_of_possession_mtls_from_header": null,
     "protected_resource_metadata": null,
     "pushed_authorization_request_endpoint": null,
     "pushed_authorization_request_endpoint_auth_method": null,
     "redirect_uri": null,
     "redis": {
       "cloud_authentication": null,
-      "cluster_max_redirections": null,
+      "cluster_max_redirections": 11,
-      "cluster_nodes": null,
+      "cluster_nodes": [
+        {
+          "ip": "127.0.1.0",
+          "port": 7379
+        },
+        {
+          "ip": "127.0.1.0",
+          "port": 7380
+        },
+        {
+          "ip": "127.0.1.0",
+          "port": 7381
+        }
+      ],
       "connect_timeout": 2000,
       "connection_is_proxied": false,
       "database": 0,
       "host": "127.0.0.1",
       "keepalive_backlog": null,
       "keepalive_pool_size": 256,
       "password": null,
       "port": 6379,
       "prefix": null,
       "read_timeout": 2000,
       "send_timeout": 2000,
       "sentinel_master": null,
       "sentinel_nodes": null,
       "sentinel_password": null,
       "sentinel_role": null,
       "sentinel_username": null,
       "server_name": null,
       "socket": null,
       "ssl": false,
       "ssl_verify": true,
       "username": null
     },
     "rediscovery_lifetime": 30,
     "refresh_token_param_name": null,
     "refresh_token_param_type": [
       "header",
       "query",
       "body"
     ],
     "refresh_tokens": true,
     "require_proof_key_for_code_exchange": null,
     "require_pushed_authorization_requests": null,
     "require_signed_request_object": null,
     "resolve_distributed_claims": false,
     "response_mode": "query",
     "response_type": [
       "code"
     ],
     "reverify": false,
     "revocation_endpoint": null,
     "revocation_endpoint_auth_method": null,
     "revocation_token_param_name": "token",
     "roles_claim": [
       "roles"
     ],
     "roles_required": null,
     "run_on_preflight": true,
     "scopes": [
       "openid"
     ],
     "scopes_claim": [
       "scope"
     ],
     "scopes_required": null,
     "search_user_info": false,
     "session_absolute_timeout": 86400,
     "session_audience": "default",
     "session_bind": null,
     "session_cookie_domain": null,
     "session_cookie_http_only": true,
     "session_cookie_name": "session",
     "session_cookie_path": "/",
     "session_cookie_same_site": "Lax",
     "session_cookie_secure": null,
     "session_enforce_same_subject": false,
     "session_hash_storage_key": false,
     "session_hash_subject": false,
     "session_idling_timeout": 900,
     "session_memcached_host": "127.0.0.1",
     "session_memcached_port": 11211,
     "session_memcached_prefix": null,
     "session_memcached_socket": null,
     "session_memcached_ssl": null,
     "session_memcached_ssl_verify": true,
     "session_remember": false,
     "session_remember_absolute_timeout": 2.592e+06,
     "session_remember_cookie_name": "remember",
     "session_remember_rolling_timeout": 604800,
     "session_request_headers": null,
     "session_response_headers": null,
     "session_rolling_timeout": 3600,
     "session_secret": null,
     "session_storage": "cookie",
     "session_store_metadata": false,
     "ssl_verify": true,
     "timeout": 10000,
     "tls_client_auth_cert_id": null,
     "tls_client_auth_ssl_verify": true,
     "token_cache_key_include_scope": false,
     "token_endpoint": null,
     "token_endpoint_auth_method": null,
     "token_exchange": null,
     "token_exchange_endpoint": null,
     "token_headers_client": null,
     "token_headers_grants": null,
     "token_headers_names": null,
     "token_headers_prefix": null,
     "token_headers_replay": null,
     "token_headers_values": null,
     "token_post_args_client": null,
     "token_post_args_names": null,
     "token_post_args_values": null,
     "unauthorized_destroy_session": true,
     "unauthorized_error_message": "Unauthorized",
     "unauthorized_redirect_uri": null,
     "unexpected_redirect_uri": null,
     "upstream_access_token_header": "authorization:bearer",
     "upstream_access_token_jwk_header": null,
     "upstream_headers": null,
     "upstream_headers_claims": null,
     "upstream_headers_names": null,
     "upstream_id_token_header": null,
     "upstream_id_token_jwk_header": null,
     "upstream_introspection_header": null,
     "upstream_introspection_jwt_header": null,
     "upstream_refresh_token_header": null,
     "upstream_session_id_header": null,
     "upstream_user_info_header": null,
     "upstream_user_info_jwt_header": null,
     "userinfo_accept": "application/json",
     "userinfo_endpoint": null,
     "userinfo_headers_client": null,
     "userinfo_headers_names": null,
     "userinfo_headers_values": null,
     "userinfo_query_args_client": null,
     "userinfo_query_args_names": null,
     "userinfo_query_args_values": null,
     "using_pseudo_issuer": false,
     "verify_claims": true,
     "verify_nonce": true,
     "verify_parameters": false,
     "verify_signature": true
   },
   "enabled": true,
   "id": "777496e1-8b35-4512-ad30-51f9fe5d3147",
   "name": "openid-connect",
   "protocols": [
     "grpc",
     "grpcs",
     "http",
     "https"
   ]
 }

Summary:
  Created: 0
  Updated: 1
  Deleted: 0
`
	expectedOutputPluginUpdateChangedNewFieldsRLA316x = `updating plugin rate-limiting-advanced (global)  {
   "config": {
     "compound_identifier": null,
     "consumer_groups": null,
     "counter_key": null,
     "custom_key": null,
     "dictionary_name": "kong_rate_limiting_counters",
     "disable_penalty": false,
     "enforce_consumer_groups": false,
     "error_code": 429,
     "error_message": "API rate limit exceeded",
     "header_name": null,
     "hide_client_headers": false,
     "identifier": "consumer",
     "limit": [
       10
     ],
     "lock_dictionary_name": "kong_locks",
     "namespace": "ZEz47TWgUrv01HenyQBQa8io06MWsp0L",
     "path": null,
     "redis": {
       "cloud_authentication": null,
       "cluster_max_redirections": 5,
       "cluster_nodes": [
         {
           "ip": "127.0.1.0",
-          "port": 6379
+          "port": 7379
         },
         {
           "ip": "127.0.1.0",
-          "port": 6380
+          "port": 7380
         },
         {
           "ip": "127.0.1.0",
-          "port": 6381
+          "port": 7381
         }
       ],
-      "connect_timeout": 2000,
+      "connect_timeout": 2005,
       "connection_is_proxied": false,
       "database": 0,
       "host": "127.0.0.5",
       "keepalive_backlog": null,
       "keepalive_pool_size": 256,
       "password": null,
       "port": 6380,
-      "read_timeout": 2000,
+      "read_timeout": 2006,
       "redis_proxy_type": null,
-      "send_timeout": 2000,
+      "send_timeout": 2007,
       "sentinel_master": "mymaster",
       "sentinel_nodes": [
         {
           "host": "127.0.2.0",
-          "port": 6379
+          "port": 8379
         },
         {
           "host": "127.0.2.0",
-          "port": 6380
+          "port": 8380
         },
         {
           "host": "127.0.2.0",
-          "port": 6381
+          "port": 8381
         }
       ],
       "sentinel_password": null,
       "sentinel_role": "master",
       "sentinel_username": null,
       "server_name": null,
       "ssl": false,
       "ssl_verify": true,
       "username": null
     },
     "retry_after_jitter_max": 0,
     "strategy": "redis",
     "sync_rate": 10,
     "throttling": null,
     "window_size": [
       60
     ],
     "window_type": "sliding"
   },
   "enabled": true,
   "id": "a1368a28-cb5c-4eee-86d8-03a6bdf94b5e",
   "name": "rate-limiting-advanced",
   "protocols": [
     "grpc",
     "grpcs",
     "http",
     "https"
   ]
 }

Summary:
  Created: 0
  Updated: 1
  Deleted: 0
`
	expectedOutputPluginUpdateChangedOldFieldsOpenIdConnect316x = `updating plugin openid-connect (global)  {
   "config": {
     "anonymous": null,
     "audience": null,
     "audience_claim": [
       "aud"
     ],
     "audience_required": null,
     "auth_methods": [
       "password",
       "client_credentials",
       "authorization_code",
       "bearer",
       "introspection",
       "userinfo",
       "kong_oauth2",
       "refresh_token",
       "session"
     ],
     "authenticated_groups_claim": null,
     "authorization_cookie_domain": null,
     "authorization_cookie_http_only": true,
     "authorization_cookie_name": "authorization",
     "authorization_cookie_path": "/",
     "authorization_cookie_same_site": "Default",
     "authorization_cookie_secure": null,
     "authorization_endpoint": null,
     "authorization_query_args_client": null,
     "authorization_query_args_names": null,
     "authorization_query_args_values": null,
     "authorization_rolling_timeout": 600,
     "bearer_token_cookie_name": null,
     "bearer_token_header_name": null,
     "bearer_token_param_type": [
       "header",
       "query",
       "body"
     ],
     "by_username_ignore_case": false,
     "cache_introspection": true,
     "cache_token_exchange": true,
     "cache_tokens": true,
     "cache_tokens_salt": "5CjRldqVE1mQtsunhqKGAAA4U3big9Xc",
     "cache_ttl": 3600,
     "cache_ttl_max": null,
     "cache_ttl_min": null,
     "cache_ttl_neg": null,
     "cache_ttl_resurrect": null,
     "cache_user_info": true,
     "claims_forbidden": null,
     "client_alg": null,
     "client_arg": "client_id",
     "client_auth": null,
     "client_credentials_param_type": [
       "header",
       "query",
       "body"
     ],
     "client_id": null,
     "client_jwk": null,
     "client_secret": null,
     "cluster_cache_items": [
       "introspection"
     ],
     "cluster_cache_redis": {
       "cloud_authentication": null,
       "cluster_max_redirections": 5,
       "cluster_nodes": null,
       "connect_timeout": 2000,
       "connection_is_proxied": false,
       "database": 0,
       "host": "127.0.0.1",
       "keepalive_backlog": null,
       "keepalive_pool_size": 256,
       "password": null,
       "port": 6379,
       "read_timeout": 2000,
       "send_timeout": 2000,
       "sentinel_master": null,
       "sentinel_nodes": null,
       "sentinel_password": null,
       "sentinel_role": null,
       "sentinel_username": null,
       "server_name": null,
       "ssl": false,
       "ssl_verify": true,
       "username": null
     },
     "cluster_cache_strategy": "off",
     "consumer_by": [
       "username",
       "custom_id"
     ],
     "consumer_claims": null,
     "consumer_groups_claim": null,
     "consumer_groups_optional": false,
     "consumer_optional": false,
     "credential_claim": [
       "sub"
     ],
     "disable_session": null,
     "discovery_headers_names": null,
     "discovery_headers_values": null,
     "display_errors": false,
     "domains": null,
     "downstream_access_token_header": null,
     "downstream_access_token_jwk_header": null,
     "downstream_headers": null,
     "downstream_headers_claims": null,
     "downstream_headers_names": null,
     "downstream_id_token_header": null,
     "downstream_id_token_jwk_header": null,
     "downstream_introspection_header": null,
     "downstream_introspection_jwt_header": null,
     "downstream_refresh_token_header": null,
     "downstream_session_id_header": null,
     "downstream_user_info_header": null,
     "downstream_user_info_jwt_header": null,
     "dpop_proof_lifetime": 300,
     "dpop_use_nonce": false,
     "enable_hs_signatures": false,
     "end_session_endpoint": null,
     "expose_error_code": true,
     "extra_jwks_uris": null,
     "forbidden_destroy_session": true,
     "forbidden_error_message": "Forbidden",
     "forbidden_redirect_uri": null,
     "groups_claim": [
       "groups"
     ],
     "groups_required": null,
     "hide_credentials": true,
     "http_proxy": null,
     "http_proxy_authorization": null,
     "http_version": 1.1,
     "https_proxy": null,
     "https_proxy_authorization": null,
     "id_token_param_name": null,
     "id_token_param_type": [
       "header",
       "query",
       "body"
     ],
     "ignore_signature": [
     ],
     "introspect_jwt_tokens": false,
     "introspection_accept": "application/json",
     "introspection_check_active": true,
     "introspection_endpoint": null,
     "introspection_endpoint_auth_method": null,
     "introspection_headers_client": null,
     "introspection_headers_names": null,
     "introspection_headers_values": null,
     "introspection_hint": "access_token",
     "introspection_post_args_client": null,
     "introspection_post_args_client_headers": null,
     "introspection_post_args_names": null,
     "introspection_post_args_values": null,
     "introspection_token_param_name": "token",
     "issuer": "https://accounts.google.test/.well-known/openid-configuration",
     "issuers_allowed": null,
     "jwks_endpoint": null,
     "jwt_session_claim": "sid",
     "jwt_session_cookie": null,
     "keepalive": true,
     "leeway": 0,
     "login_action": "upstream",
     "login_methods": [
       "authorization_code"
     ],
     "login_redirect_mode": "fragment",
     "login_redirect_uri": null,
     "login_tokens": [
       "id_token"
     ],
     "logout_methods": [
       "POST",
       "DELETE"
     ],
     "logout_post_arg": null,
     "logout_query_arg": null,
     "logout_redirect_uri": null,
     "logout_revoke": false,
     "logout_revoke_access_token": true,
     "logout_revoke_refresh_token": true,
     "logout_uri_suffix": null,
     "max_age": null,
     "mtls_introspection_endpoint": null,
     "mtls_revocation_endpoint": null,
     "mtls_token_endpoint": null,
     "no_proxy": null,
     "password_param_type": [
       "header",
       "query",
       "body"
     ],
     "preserve_query_args": false,
     "principals": {
       "directory": "default",
       "enabled": false,
       "error_on_miss": true,
       "match_consumer": true,
       "match_consumer_groups": true,
       "principal_by": null,
       "principal_claim": null
     },
     "proof_of_possession_auth_methods_validation": true,
     "proof_of_possession_dpop": "off",
     "proof_of_possession_mtls": "off",
     "proof_of_possession_mtls_from_header": null,
     "protected_resource_metadata": null,
     "pushed_authorization_request_endpoint": null,
     "pushed_authorization_request_endpoint_auth_method": null,
     "redirect_uri": null,
     "redis": {
       "cloud_authentication": null,
       "connect_timeout": 2000,
       "connection_is_proxied": false,
       "database": 0,
       "host": "127.0.0.1",
       "keepalive_backlog": null,
       "keepalive_pool_size": 256,
       "password": null,
       "port": 6379,
       "prefix": null,
       "read_timeout": 2000,
       "send_timeout": 2000,
       "sentinel_master": null,
       "sentinel_nodes": null,
       "sentinel_password": null,
       "sentinel_role": null,
       "sentinel_username": null,
       "server_name": null,
       "socket": null,
       "ssl": false,
       "ssl_verify": true,
       "username": null
     },
     "rediscovery_lifetime": 30,
     "refresh_token_param_name": null,
     "refresh_token_param_type": [
       "header",
       "query",
       "body"
     ],
     "refresh_tokens": true,
     "require_proof_key_for_code_exchange": null,
     "require_pushed_authorization_requests": null,
     "require_signed_request_object": null,
     "resolve_distributed_claims": false,
     "response_mode": "query",
     "response_type": [
       "code"
     ],
     "reverify": false,
     "revocation_endpoint": null,
     "revocation_endpoint_auth_method": null,
     "revocation_token_param_name": "token",
     "roles_claim": [
       "roles"
     ],
     "roles_required": null,
     "run_on_preflight": true,
     "scopes": [
       "openid"
     ],
     "scopes_claim": [
       "scope"
     ],
     "scopes_required": null,
     "search_user_info": false,
     "session_absolute_timeout": 86400,
     "session_audience": "default",
     "session_bind": null,
     "session_cookie_domain": null,
     "session_cookie_http_only": true,
     "session_cookie_name": "session",
     "session_cookie_path": "/",
     "session_cookie_same_site": "Lax",
     "session_cookie_secure": null,
     "session_enforce_same_subject": false,
     "session_hash_storage_key": false,
     "session_hash_subject": false,
     "session_idling_timeout": 900,
     "session_memcached_host": "127.0.0.1",
     "session_memcached_port": 11211,
     "session_memcached_prefix": null,
     "session_memcached_socket": null,
     "session_memcached_ssl": null,
     "session_memcached_ssl_verify": true,
-    "session_redis_cluster_max_redirections": null,
+    "session_redis_cluster_max_redirections": 7,
-    "session_redis_cluster_nodes": null,
+    "session_redis_cluster_nodes": [
+      {
+        "ip": "127.0.1.0",
+        "port": 6379
+      },
+      {
+        "ip": "127.0.1.0",
+        "port": 6380
+      },
+      {
+        "ip": "127.0.1.0",
+        "port": 6381
+      }
+    ],
     "session_remember": false,
     "session_remember_absolute_timeout": 2.592e+06,
     "session_remember_cookie_name": "remember",
     "session_remember_rolling_timeout": 604800,
     "session_request_headers": null,
     "session_response_headers": null,
     "session_rolling_timeout": 3600,
     "session_secret": null,
     "session_storage": "cookie",
     "session_store_metadata": false,
     "ssl_verify": true,
     "timeout": 10000,
     "tls_client_auth_cert_id": null,
     "tls_client_auth_ssl_verify": true,
     "token_cache_key_include_scope": false,
     "token_endpoint": null,
     "token_endpoint_auth_method": null,
     "token_exchange": null,
     "token_exchange_endpoint": null,
     "token_headers_client": null,
     "token_headers_grants": null,
     "token_headers_names": null,
     "token_headers_prefix": null,
     "token_headers_replay": null,
     "token_headers_values": null,
     "token_post_args_client": null,
     "token_post_args_names": null,
     "token_post_args_values": null,
     "unauthorized_destroy_session": true,
     "unauthorized_error_message": "Unauthorized",
     "unauthorized_redirect_uri": null,
     "unexpected_redirect_uri": null,
     "upstream_access_token_header": "authorization:bearer",
     "upstream_access_token_jwk_header": null,
     "upstream_headers": null,
     "upstream_headers_claims": null,
     "upstream_headers_names": null,
     "upstream_id_token_header": null,
     "upstream_id_token_jwk_header": null,
     "upstream_introspection_header": null,
     "upstream_introspection_jwt_header": null,
     "upstream_refresh_token_header": null,
     "upstream_session_id_header": null,
     "upstream_user_info_header": null,
     "upstream_user_info_jwt_header": null,
     "userinfo_accept": "application/json",
     "userinfo_endpoint": null,
     "userinfo_headers_client": null,
     "userinfo_headers_names": null,
     "userinfo_headers_values": null,
     "userinfo_query_args_client": null,
     "userinfo_query_args_names": null,
     "userinfo_query_args_values": null,
     "using_pseudo_issuer": false,
     "verify_claims": true,
     "verify_nonce": true,
     "verify_parameters": false,
     "verify_signature": true
   },
   "enabled": true,
   "id": "777496e1-8b35-4512-ad30-51f9fe5d3147",
   "name": "openid-connect",
   "protocols": [
     "grpc",
     "grpcs",
     "http",
     "https"
   ]
 }

Summary:
  Created: 0
  Updated: 1
  Deleted: 0
`
	expectedOutputPluginUpdateChangedOldFieldsRLA316x = `updating plugin rate-limiting-advanced (global)  {
   "config": {
     "compound_identifier": null,
     "consumer_groups": null,
     "counter_key": null,
     "custom_key": null,
     "dictionary_name": "kong_rate_limiting_counters",
     "disable_penalty": false,
     "enforce_consumer_groups": false,
     "error_code": 429,
     "error_message": "API rate limit exceeded",
     "header_name": null,
     "hide_client_headers": false,
     "identifier": "consumer",
     "limit": [
       10
     ],
     "lock_dictionary_name": "kong_locks",
     "namespace": "ZEz47TWgUrv01HenyQBQa8io06MWsp0L",
     "path": null,
     "redis": {
       "cloud_authentication": null,
       "cluster_addresses": [
-        "127.0.1.0:6379",
+        "127.0.1.0:7379",
-        "127.0.1.0:6380",
+        "127.0.1.0:7380",
-        "127.0.1.0:6381"
+        "127.0.1.0:7381"
       ],
       "cluster_max_redirections": 5,
       "connection_is_proxied": false,
       "database": 0,
       "host": "127.0.0.5",
       "keepalive_backlog": null,
       "keepalive_pool_size": 256,
       "password": null,
       "port": 6380,
       "redis_proxy_type": null,
       "sentinel_addresses": [
-        "127.0.2.0:6379",
+        "127.0.2.0:8379",
-        "127.0.2.0:6380",
+        "127.0.2.0:8380",
-        "127.0.2.0:6381"
+        "127.0.2.0:8381"
       ],
       "sentinel_master": "mymaster",
       "sentinel_password": null,
       "sentinel_role": "master",
       "sentinel_username": null,
       "server_name": null,
       "ssl": false,
       "ssl_verify": true,
-      "timeout": 2000,
+      "timeout": 2007,
       "username": null
     },
     "retry_after_jitter_max": 0,
     "strategy": "redis",
-    "sync_rate": 10,
+    "sync_rate": 11,
     "throttling": null,
     "window_size": [
       60
     ],
     "window_type": "sliding"
   },
   "enabled": true,
   "id": "a1368a28-cb5c-4eee-86d8-03a6bdf94b5e",
   "name": "rate-limiting-advanced",
   "protocols": [
     "grpc",
     "grpcs",
     "http",
     "https"
   ]
 }

Summary:
  Created: 0
  Updated: 1
  Deleted: 0
`
)
