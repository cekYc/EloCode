use actix_web::{web, App, HttpServer, HttpResponse, middleware};
use actix_cors::Cors;
use serde::Deserialize;
use log::info;

use elocode_anonymizer::{anonymize, AnonymizeConfig, is_language_supported, supported_languages, ENGINE};

/// Request body for the anonymize endpoint
#[derive(Debug, Deserialize)]
struct AnonymizeRequest {
    /// Source code to anonymize
    code: String,
    /// Programming language (e.g., "go", "rust", "python")
    language: String,
    /// Optional configuration overrides
    #[serde(default)]
    config: AnonymizeConfig,
}

/// POST /api/anonymize — Main anonymization endpoint
async fn handle_anonymize(body: web::Json<AnonymizeRequest>) -> HttpResponse {
    let req = body.into_inner();

    if req.code.is_empty() {
        return HttpResponse::BadRequest().json(serde_json::json!({
            "error": "code field is required"
        }));
    }

    if req.code.len() > 500_000 {
        return HttpResponse::BadRequest().json(serde_json::json!({
            "error": "code exceeds maximum size (500KB)"
        }));
    }

    info!(
        "Anonymizing {} bytes of {} code (secrets={}, names={})",
        req.code.len(),
        req.language,
        req.config.redact_secrets,
        req.config.anonymize_names
    );

    HttpResponse::Ok().json(anonymize(&req.code, &req.language, &req.config))
}

/// GET /api/languages — List supported languages
async fn handle_languages() -> HttpResponse {
    HttpResponse::Ok().json(serde_json::json!({
        "languages": supported_languages(),
    }))
}

/// GET /api/check — Check if a language is supported
async fn handle_check(query: web::Query<CheckQuery>) -> HttpResponse {
    HttpResponse::Ok().json(serde_json::json!({
        "language": query.language,
        "supported": is_language_supported(&query.language),
    }))
}

#[derive(Debug, Deserialize)]
struct CheckQuery {
    language: String,
}

/// GET /health — Health check endpoint
async fn health() -> HttpResponse {
    HttpResponse::Ok().json(serde_json::json!({
        "status": "ok",
        "service": "elocode-anonymizer",
        "version": env!("CARGO_PKG_VERSION"),
        "engine": ENGINE
    }))
}

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    env_logger::Builder::from_env(env_logger::Env::default().default_filter_or("info")).init();

    let port = std::env::var("ANONYMIZER_PORT").unwrap_or_else(|_| "8090".to_string());
    let bind_addr = format!("0.0.0.0:{}", port);

    info!("🔒 EloCode Anonymizer Engine starting on {}", bind_addr);
    info!("   Supported languages: {:?}", supported_languages());

    HttpServer::new(|| {
        let cors = Cors::default()
            .allow_any_origin()
            .allow_any_method()
            .allow_any_header()
            .max_age(3600);

        App::new()
            .wrap(cors)
            .wrap(middleware::Logger::default())
            .route("/health", web::get().to(health))
            .route("/api/anonymize", web::post().to(handle_anonymize))
            .route("/api/languages", web::get().to(handle_languages))
            .route("/api/check", web::get().to(handle_check))
    })
    .bind(&bind_addr)?
    .run()
    .await
}
