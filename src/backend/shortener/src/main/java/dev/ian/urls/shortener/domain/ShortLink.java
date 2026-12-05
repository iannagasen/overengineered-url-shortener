package dev.ian.urls.shortener.domain;

import java.time.Instant;

public record ShortLink(
   String code,
   String originalUrl,
   Instant createdAt ) {
}
