package dev.ian.urls.shortener.persistence;

import dev.ian.urls.shortener.domain.ShortLink;
import org.springframework.data.jpa.repository.JpaRepository;

import java.util.Optional;

public interface ShortLinkRepository extends JpaRepository< ShortLinkEntity, Long > {

   Optional< ShortLink > findByCode( String code );

   boolean existsByCode( String code );
}
