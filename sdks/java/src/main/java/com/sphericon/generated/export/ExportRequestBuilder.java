package com.sphericon.generated.export;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.RequestAdapter;
import com.sphericon.generated.export.audit.AuditRequestBuilder;
import com.sphericon.generated.export.contacts.ContactsRequestBuilder;
import com.sphericon.generated.export.erasures.ErasuresRequestBuilder;
import com.sphericon.generated.export.events.EventsRequestBuilder;
import com.sphericon.generated.export.messages.MessagesRequestBuilder;
import com.sphericon.generated.export.removals.RemovalsRequestBuilder;
import java.util.HashMap;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /export
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ExportRequestBuilder extends BaseRequestBuilder {
    /**
     * The audit property
     * @return a {@link AuditRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public AuditRequestBuilder audit() {
        return new AuditRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The contacts property
     * @return a {@link ContactsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ContactsRequestBuilder contacts() {
        return new ContactsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The erasures property
     * @return a {@link ErasuresRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ErasuresRequestBuilder erasures() {
        return new ErasuresRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The events property
     * @return a {@link EventsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EventsRequestBuilder events() {
        return new EventsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The messages property
     * @return a {@link MessagesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public MessagesRequestBuilder messages() {
        return new MessagesRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The removals property
     * @return a {@link RemovalsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public RemovalsRequestBuilder removals() {
        return new RemovalsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * Instantiates a new {@link ExportRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ExportRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/export", pathParameters);
    }
    /**
     * Instantiates a new {@link ExportRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ExportRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/export", rawUrl);
    }
}
