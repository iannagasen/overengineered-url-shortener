package dev.ian.urls.shortener.service;

import dev.ian.urls.shortener.domain.InvalidUrlReason;
import dev.ian.urls.shortener.domain.ShortLink;
import dev.ian.urls.shortener.metrics.Events;
import dev.ian.urls.shortener.persistence.ShortLinkEntity;
import dev.ian.urls.shortener.persistence.ShortLinkRepository;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;
import org.mockito.ArgumentCaptor;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.context.ApplicationEventPublisher;

import java.time.Instant;
import java.util.Optional;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.times;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

@ExtendWith( MockitoExtension.class )
class ShortenerServiceTest {

   @InjectMocks
   private ShortenerService sut;

   @Mock
   private ShortLinkRepository repository;

   @Mock
   private ApplicationEventPublisher events;

   private static final String URL = "https://example.com/some/long/path?q=1";
   private static final String SEVEN_ALPHANUMERIC = "[0-9A-Za-z]{7}";

   @Test
   void testShorten_givenValidUrl_thenSaveAndReturnShortLink() {
      // Setup
      when( repository.existsByCode( anyString() ) ).thenReturn( false );

      // Execute
      ShortLink result = sut.shorten( URL );

      // Assert
      ArgumentCaptor< ShortLinkEntity > saved = ArgumentCaptor.forClass( ShortLinkEntity.class );
      verify( repository ).save( saved.capture() );
      // The event carries the same link the service returns (records compare by value)
      verify( events ).publishEvent( new Events.LinkPersisted( result ) );

      assertThat( result.code() ).matches( SEVEN_ALPHANUMERIC );
      assertThat( result.originalUrl() ).isEqualTo( URL );
      assertThat( result.createdAt() ).isBeforeOrEqualTo( Instant.now() );

      assertThat( saved.getValue().getCode() ).isEqualTo( result.code() );
      assertThat( saved.getValue().getOriginalUrl() ).isEqualTo( URL );
      assertThat( saved.getValue().getCreatedAt() ).isEqualTo( result.createdAt() );
   }

   @Test
   void testShorten_givenCodeCollisionBelowMaxAttempts_thenRetriesUntilUniqueCode() {
      // Setup
      when( repository.existsByCode( anyString() ) ).thenReturn( true, true, false );

      // Execute
      sut.shorten( URL );

      // Assert
      verify( repository, times( 3 ) ).existsByCode( anyString() );
      verify( repository, times( 1 ) ).save( any() );
      verify( events, times( 1 ) ).publishEvent( any( Events.LinkPersisted.class ) );
   }

   @Test
   void testShorten_givenCodeCollisionOnEveryAttempt_thenThrowsWithoutSaving() {
      // Setup
      when( repository.existsByCode( anyString() ) ).thenReturn( true );

      // Execute and Assert
      assertThatThrownBy( () -> sut.shorten( URL ) ).isInstanceOf( IllegalStateException.class );
      verify( repository, times( 5 ) ).existsByCode( anyString() );
      verify( repository, never() ).save( any() );
      verify( events, never() ).publishEvent( any( Events.LinkPersisted.class ) );
   }

   // One URL per reason: the full classification is covered in UrlValidatorTest
   @ParameterizedTest
   @CsvSource( textBlock = """
      ,                    BLANK
      'not a url',         MALFORMED
      'example.com',       MISSING_SCHEME
      'ftp://example.com', UNSUPPORTED_SCHEME
      'https:example.com', INVALID_HOST
      """ )
   void testShorten_givenInvalidUrl_thenRejectAndPublishReason( String url, InvalidUrlReason expected ) {
      // Execute and Assert
      assertThatThrownBy( () -> sut.shorten( url ) ).isInstanceOf( IllegalArgumentException.class );
      verify( repository, never() ).save( any() );
      verify( events ).publishEvent( new Events.UrlRejected( expected ) );
      verify( events, never() ).publishEvent( any( Events.LinkPersisted.class ) );
   }

   @Test
   void testResolve_givenExistingCode_thenReturnLink() {
      ShortLink link = new ShortLink( "abc1234", URL, Instant.now() );
      when( repository.findByCode( "abc1234" ) ).thenReturn( Optional.of( link ) );

      assertThat( sut.resolve( "abc1234" ) ).contains( link );
      verify( events ).publishEvent( new Events.LookupFound() );
      verify( events, never() ).publishEvent( any( Events.LookupNotFound.class ) );
   }

   @Test
   void testResolve_givenUnknownCode_thenReturnEmpty() {
      when( repository.findByCode( "missing" ) ).thenReturn( Optional.empty() );

      assertThat( sut.resolve( "missing" ) ).isEmpty();
      verify( events ).publishEvent( new Events.LookupNotFound() );
      verify( events, never() ).publishEvent( any( Events.LookupFound.class ) );
   }
}
