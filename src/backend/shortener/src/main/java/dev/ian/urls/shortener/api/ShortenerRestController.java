package dev.ian.urls.shortener.api;

import dev.ian.urls.shortener.ShortenerRestContract;
import dev.ian.urls.shortener.domain.ShortLink;
import dev.ian.urls.shortener.service.ShortenerService;
import lombok.RequiredArgsConstructor;
import org.springframework.http.HttpStatus;
import org.springframework.http.ProblemDetail;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;

import java.net.URI;

@RestController
@RequiredArgsConstructor
public class ShortenerRestController implements ShortenerRestContract {

   private final ShortenerService shortenerService;

   @Override
   @PostMapping( "/api/links" )
   public ResponseEntity< ShortLink > shorten( @RequestBody ShortenRequest request ) {
      ShortLink shortLink = shortenerService.shorten( request.url() );
      return ResponseEntity.created( URI.create( "/" + shortLink.code() ) ).body( shortLink );
   }

   @Override
   @GetMapping( "/{code}" )
   public ResponseEntity< Void > redirect( @PathVariable String code ) {
      return shortenerService.resolve( code )
         .map( link -> ResponseEntity.status( HttpStatus.FOUND )
            .location( URI.create( link.originalUrl() ) )
            .< Void >build() )
         .orElseGet( () -> ResponseEntity
            .notFound()
            .build() );
   }

   @ExceptionHandler( IllegalArgumentException.class )
   ProblemDetail handleInvalidUrl( IllegalArgumentException e ) {
      return ProblemDetail.forStatusAndDetail( HttpStatus.BAD_REQUEST, e.getMessage() );
   }
}
