package dev.ian.urls.shortener.domain;

import lombok.experimental.UtilityClass;

import java.net.URI;
import java.util.Optional;

@UtilityClass
public final class UrlValidator {
   public static Optional< InvalidUrlReason > validate( String url ) {
      if ( url == null || url.isBlank() ) {
         return Optional.of( InvalidUrlReason.BLANK );
      }

      URI uri;
      try {
         uri = URI.create( url );
      } catch ( IllegalArgumentException e ) {
         return Optional.of( InvalidUrlReason.MALFORMED );
      }

      String scheme = uri.getScheme();
      if ( scheme == null ) {
         return Optional.of( InvalidUrlReason.MISSING_SCHEME );
      }

      if ( !"http".equalsIgnoreCase( scheme ) && !"https".equalsIgnoreCase( scheme ) ) {
         return Optional.of( InvalidUrlReason.UNSUPPORTED_SCHEME );
      }

      String host = uri.getHost();
      if ( host == null || host.isBlank() ) {
         return Optional.of( InvalidUrlReason.INVALID_HOST );
      }

      return Optional.empty();
   }
}
