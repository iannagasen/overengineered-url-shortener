package dev.ian.urls.shortener.metrics;

import io.micrometer.core.instrument.Counter;
import io.micrometer.core.instrument.MeterRegistry;
import org.springframework.stereotype.Component;
import org.springframework.transaction.event.TransactionPhase;
import org.springframework.transaction.event.TransactionalEventListener;

@Component
public class PersistedLinkMetrics {

   private static final String PERSISTED_LINKS_COUNTER = "shortener.links.persisted";

   private final Counter persistedLinksCounter;

   public PersistedLinkMetrics( MeterRegistry registry ) {
      this.persistedLinksCounter = Counter.builder( PERSISTED_LINKS_COUNTER )
         .description( "short links successfully persisted" )
         .register( registry );
   }

   @TransactionalEventListener( phase = TransactionPhase.AFTER_COMMIT )
   void onLinkPersisted( Events.LinkPersisted linkPersisted ) {
      persistedLinksCounter.increment();
   }

}
