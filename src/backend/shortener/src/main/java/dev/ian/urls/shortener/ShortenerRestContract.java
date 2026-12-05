package dev.ian.urls.shortener;

import dev.ian.urls.shortener.api.ShortenRequest;
import dev.ian.urls.shortener.domain.ShortLink;
import org.springframework.http.ResponseEntity;

public interface ShortenerRestContract {

   ResponseEntity<ShortLink> shorten( ShortenRequest request );

   ResponseEntity<Void> redirect( String code );

}
