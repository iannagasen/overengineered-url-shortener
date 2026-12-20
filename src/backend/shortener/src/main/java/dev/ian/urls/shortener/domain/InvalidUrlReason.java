package dev.ian.urls.shortener.domain;

import lombok.Getter;

@Getter
public enum InvalidUrlReason {
   BLANK( "blank" ),
   MALFORMED( "malformed" ),
   MISSING_SCHEME( "missing_scheme" ),
   UNSUPPORTED_SCHEME( "unsupported_scheme" ),
   INVALID_HOST( "invalid_host" );

   private final String tagValue;

   InvalidUrlReason( String tagValue ) {
      this.tagValue = tagValue;
   }
}
