package dev.ian.urls.shortener.metrics;

import dev.ian.urls.shortener.domain.InvalidUrlReason;

public sealed interface Events {

   record LinkPersisted( ) implements Events {}

   record LookupFound( ) implements Events {}

   record LookupNotFound( ) implements Events {}

   record UrlRejected( InvalidUrlReason reason ) implements Events {}

}
