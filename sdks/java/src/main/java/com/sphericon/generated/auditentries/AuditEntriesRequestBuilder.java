package com.sphericon.generated.auditentries;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.QueryParameters;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.AuditAction;
import com.sphericon.generated.models.AuditActorKind;
import com.sphericon.generated.models.AuditEntryPage;
import com.sphericon.generated.models.ProblemDetails;
import java.time.OffsetDateTime;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /audit-entries
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AuditEntriesRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link AuditEntriesRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public AuditEntriesRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/audit-entries{?action,actorId,actorKind,from,ip,page,pageSize,requestId,targetId,targetType,to}", pathParameters);
    }
    /**
     * Instantiates a new {@link AuditEntriesRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public AuditEntriesRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/audit-entries{?action,actorId,actorKind,from,ip,page,pageSize,requestId,targetId,targetType,to}", rawUrl);
    }
    /**
     * List the Workspace&apos;s Audit log, newest first (Enterprise; needs the `audit:read` scope)
     * @return a {@link AuditEntryPage}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public AuditEntryPage get() {
        return get(null);
    }
    /**
     * List the Workspace&apos;s Audit log, newest first (Enterprise; needs the `audit:read` scope)
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link AuditEntryPage}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public AuditEntryPage get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, AuditEntryPage::createFromDiscriminatorValue);
    }
    /**
     * List the Workspace&apos;s Audit log, newest first (Enterprise; needs the `audit:read` scope)
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * List the Workspace&apos;s Audit log, newest first (Enterprise; needs the `audit:read` scope)
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.GET, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, GetRequestConfiguration::new, x -> x.queryParameters);
        requestInfo.headers.tryAdd("Accept", "application/json");
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link AuditEntriesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public AuditEntriesRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new AuditEntriesRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * List the Workspace&apos;s Audit log, newest first (Enterprise; needs the `audit:read` scope)
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetQueryParameters implements QueryParameters {
        /**
         * Only entries with exactly this action
         */
        @jakarta.annotation.Nullable
        public AuditAction action;
        /**
         * Only entries by the actor with this id (a User id or an API token id); ignored for the staff member kind
         */
        @jakarta.annotation.Nullable
        public String actorId;
        /**
         * Only entries by this kind of actor
         */
        @jakarta.annotation.Nullable
        public AuditActorKind actorKind;
        /**
         * Only entries at or after this time
         */
        @jakarta.annotation.Nullable
        public OffsetDateTime from;
        /**
         * Only entries from this client address
         */
        @jakarta.annotation.Nullable
        public String ip;
        /**
         * The number of the page, from 1: 1 when absent. A page past the last one is empty
         */
        @jakarta.annotation.Nullable
        public Integer page;
        /**
         * Most items on the page: 25 when absent, at most 100; a larger size is refused
         */
        @jakarta.annotation.Nullable
        public Integer pageSize;
        /**
         * Only entries made under this request id
         */
        @jakarta.annotation.Nullable
        public String requestId;
        /**
         * Only entries about the target with this id
         */
        @jakarta.annotation.Nullable
        public String targetId;
        /**
         * Only entries about this target type, e.g. integration
         */
        @jakarta.annotation.Nullable
        public String targetType;
        /**
         * Only entries strictly before this time
         */
        @jakarta.annotation.Nullable
        public OffsetDateTime to;
        /**
         * Extracts the query parameters into a map for the URI template parsing.
         * @return a {@link Map<String, Object>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, Object> toQueryParameters() {
            final Map<String, Object> allQueryParams = new HashMap();
            allQueryParams.put("action", action);
            allQueryParams.put("actorKind", actorKind);
            allQueryParams.put("actorId", actorId);
            allQueryParams.put("from", from);
            allQueryParams.put("ip", ip);
            allQueryParams.put("page", page);
            allQueryParams.put("pageSize", pageSize);
            allQueryParams.put("requestId", requestId);
            allQueryParams.put("targetId", targetId);
            allQueryParams.put("targetType", targetType);
            allQueryParams.put("to", to);
            return allQueryParams;
        }
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetRequestConfiguration extends BaseRequestConfiguration {
        /**
         * Request query parameters
         */
        @jakarta.annotation.Nullable
        public GetQueryParameters queryParameters = new GetQueryParameters();
    }
}
