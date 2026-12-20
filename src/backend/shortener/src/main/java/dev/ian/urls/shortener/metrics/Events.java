package dev.ian.urls.shortener.metrics;

public sealed interface Events {

   record LinkPersisted( String code ) implements Events {}

   record LookupFound( ) implements Events {}

   record LookupNotFound( ) implements Events {}

}
