package dev.ian.urls.shortener.persistence;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.Table;
import lombok.AccessLevel;
import lombok.Getter;
import lombok.NoArgsConstructor;

import java.time.Instant;

@Entity
@Table( name = "short_links" )
@Getter
@NoArgsConstructor( access = AccessLevel.PROTECTED )
public class ShortLinkEntity {

   @Id
   @GeneratedValue( strategy = GenerationType.IDENTITY )
   private Long id;

   @Column( nullable = false, unique = true, length = 16 )
   private String code;

   @Column( name = "original_url", nullable = false, columnDefinition = "text" )
   private String originalUrl;

   @Column( name = "created_at", nullable = false )
   private Instant createdAt;

   public ShortLinkEntity( String code, String originalUrl, Instant createdAt ) {
      this.code = code;
      this.originalUrl = originalUrl;
      this.createdAt = createdAt;
   }
}
