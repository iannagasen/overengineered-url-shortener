package dev.ian.urls.shortener.service;

import dev.ian.urls.shortener.domain.ShortLink;
import dev.ian.urls.shortener.metrics.Events;
import dev.ian.urls.shortener.persistence.ShortLinkEntity;
import dev.ian.urls.shortener.persistence.ShortLinkRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.context.ApplicationEventPublisher;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.net.URI;
import java.security.SecureRandom;
import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.Optional;
import java.util.stream.Stream;

import static java.util.function.Predicate.not;

@Service
@RequiredArgsConstructor
public class ShortenerService {

   private static final String ALPHABET = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz";
   private static final int CODE_LENGTH = 7;
   private static final int MAX_ATTEMPTS = 5;

   private final ShortLinkRepository repository;
   private final SecureRandom random = new SecureRandom();
   private final ApplicationEventPublisher events;

   @Transactional
   public ShortLink shorten( String originalUrl ) {
      validate( originalUrl );

      var shortenLink = Stream.generate( this::generateCode )
         .limit( MAX_ATTEMPTS )
         .filter( not( repository::existsByCode ) )
         .findFirst()
         .map( code -> saveShortLink( code, originalUrl ) )
         .orElseThrow( () -> new IllegalStateException( "Could not generate a unique code after " + MAX_ATTEMPTS + " attempts" ) );

      events.publishEvent( new Events.LinkPersisted( shortenLink.code() ) );

      return shortenLink;
   }

   @Transactional( readOnly = true )
   public Optional< ShortLink > resolve( String code ) {
      var link = repository.findByCode( code );

      events.publishEvent( link.isPresent() ? new Events.LookupFound() : new Events.LookupNotFound() );

      return link;
   }

   private void validate( String url ) {
      if ( url == null || url.isBlank() ) {
         throw new IllegalArgumentException( "URL must not be blank" );
      }
      URI uri;
      try {
         uri = URI.create( url );
      } catch ( IllegalArgumentException e ) {
         throw new IllegalArgumentException( "Invalid URL: " + url, e );
      }
      String scheme = uri.getScheme();
      if ( !( "http".equalsIgnoreCase( scheme ) || "https".equalsIgnoreCase( scheme ) ) || uri.getHost() == null ) {
         throw new IllegalArgumentException( "URL must be an absolute http(s) URL: " + url );
      }
   }

   private String generateCode() {
      StringBuilder sb = new StringBuilder( CODE_LENGTH );
      for ( int i = 0; i < CODE_LENGTH; i++ ) {
         sb.append( ALPHABET.charAt( random.nextInt( ALPHABET.length() ) ) );
      }
      return sb.toString();
   }

   private ShortLink saveShortLink( String code, String originalUrl ) {
      ShortLink shortLink = new ShortLink( code, originalUrl, Instant.now().truncatedTo( ChronoUnit.MICROS ) );
      repository.save( new ShortLinkEntity( shortLink.code(), shortLink.originalUrl(), shortLink.createdAt() ) );
      return shortLink;
   }
}
