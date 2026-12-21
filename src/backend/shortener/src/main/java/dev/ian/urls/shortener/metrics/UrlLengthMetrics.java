package dev.ian.urls.shortener.metrics;

import io.micrometer.core.instrument.DistributionSummary;
import io.micrometer.core.instrument.MeterRegistry;
import org.springframework.stereotype.Component;
import org.springframework.transaction.event.TransactionPhase;
import org.springframework.transaction.event.TransactionalEventListener;

@Component
public class UrlLengthMetrics {

   private static final String URL_LENGTH_METER_NAME = "shortener.url.length";

   private final DistributionSummary urlLength;

   public UrlLengthMetrics( MeterRegistry meterRegistry ) {
      this.urlLength = DistributionSummary.builder( URL_LENGTH_METER_NAME )
         .baseUnit( "chars" )
         .serviceLevelObjectives( 50, 100, 200, 500, 1000, 2000 )
         .description( "length of shortened URLs, in characters" )
         .register( meterRegistry );
   }

   @TransactionalEventListener( phase = TransactionPhase.AFTER_COMMIT )
   void onLinkPersisted( Events.LinkPersisted linkPersisted ) {
      urlLength.record( linkPersisted.shortLink().originalUrl().length() );
   }
}
