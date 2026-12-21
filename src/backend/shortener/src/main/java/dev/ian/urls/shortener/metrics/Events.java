package dev.ian.urls.shortener.metrics;

import dev.ian.urls.shortener.domain.InvalidUrlReason;
import dev.ian.urls.shortener.domain.ShortLink;

public sealed interface Events {

   record LinkPersisted( ShortLink shortLink ) implements Events {}

   record LookupFound( ) implements Events {}

   record LookupNotFound( ) implements Events {}

   record UrlRejected( InvalidUrlReason reason ) implements Events {}

}
