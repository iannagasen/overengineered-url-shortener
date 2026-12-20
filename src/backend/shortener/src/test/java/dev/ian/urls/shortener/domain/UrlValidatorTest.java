package dev.ian.urls.shortener.domain;

import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;
import org.junit.jupiter.params.provider.ValueSource;

import static org.assertj.core.api.Assertions.assertThat;

class UrlValidatorTest {

   // Checks run in a fixed order and the first failing one wins, e.g. javascript:alert(1)
   // also has no host but is UNSUPPORTED_SCHEME
   @ParameterizedTest
   @CsvSource( textBlock = """
      ,                         BLANK
      '',                       BLANK
      '   ',                    BLANK
      'not a url',              MALFORMED
      'https://',               MALFORMED
      'http://[::1',            MALFORMED
      'http://example.com/a b', MALFORMED
      'example.com',            MISSING_SCHEME
      'not-a-url',              MISSING_SCHEME
      '/relative/path',         MISSING_SCHEME
      'ftp://example.com',      UNSUPPORTED_SCHEME
      'javascript:alert(1)',    UNSUPPORTED_SCHEME
      'https:example.com',      INVALID_HOST
      'http:///path',           INVALID_HOST
      'http://exa_mple.com',    INVALID_HOST
      """ )
   void testValidate_givenInvalidUrl_thenReturnsReason( String url, InvalidUrlReason expected ) {
      assertThat( UrlValidator.validate( url ) ).contains( expected );
   }

   @ParameterizedTest
   @ValueSource( strings = { "https://example.com/some/long/path?q=1", "HTTPS://Example.com", "http://localhost:8080/path" } )
   void testValidate_givenValidUrl_thenReturnsEmpty( String url ) {
      assertThat( UrlValidator.validate( url ) ).isEmpty();
   }

}
