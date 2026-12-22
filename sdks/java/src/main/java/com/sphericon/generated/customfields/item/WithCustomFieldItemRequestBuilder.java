package com.sphericon.generated.customfields.item;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.customfields.item.unreadcount.UnreadCountRequestBuilder;
import com.sphericon.generated.models.CustomFieldResource;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.UpdateCustomFieldInput;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /custom-fields/{customFieldId}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WithCustomFieldItemRequestBuilder extends BaseRequestBuilder {
    /**
     * The unreadCount property
     * @return a {@link UnreadCountRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public UnreadCountRequestBuilder unreadCount() {
        return new UnreadCountRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * Instantiates a new {@link WithCustomFieldItemRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithCustomFieldItemRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/custom-fields/{customFieldId}", pathParameters);
    }
    /**
     * Instantiates a new {@link WithCustomFieldItemRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithCustomFieldItemRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/custom-fields/{customFieldId}", rawUrl);
    }
    /**
     * Get a custom field by ID. The answer&apos;s `ETag` is its Revision
     * @return a {@link CustomFieldResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public CustomFieldResource get() {
        return get(null);
    }
    /**
     * Get a custom field by ID. The answer&apos;s `ETag` is its Revision
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link CustomFieldResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public CustomFieldResource get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, CustomFieldResource::createFromDiscriminatorValue);
    }
    /**
     * Rename a custom field or change its type, by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. The answer&apos;s `ETag` is the new Revision. Refused with 409 while a segment, a rule or a scheduled broadcast tests the field with an operator the new type does not take (`usedBy` names them).
     * @param body Request body for updating a custom field: its key never changes
     * @return a {@link CustomFieldResource}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public CustomFieldResource patch(@jakarta.annotation.Nonnull final UpdateCustomFieldInput body) {
        return patch(body, null);
    }
    /**
     * Rename a custom field or change its type, by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. The answer&apos;s `ETag` is the new Revision. Refused with 409 while a segment, a rule or a scheduled broadcast tests the field with an operator the new type does not take (`usedBy` names them).
     * @param body Request body for updating a custom field: its key never changes
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link CustomFieldResource}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public CustomFieldResource patch(@jakarta.annotation.Nonnull final UpdateCustomFieldInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PatchRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPatchRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("412", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("428", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, CustomFieldResource::createFromDiscriminatorValue);
    }
    /**
     * Get a custom field by ID. The answer&apos;s `ETag` is its Revision
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Get a custom field by ID. The answer&apos;s `ETag` is its Revision
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.GET, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, GetRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        return requestInfo;
    }
    /**
     * Rename a custom field or change its type, by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. The answer&apos;s `ETag` is the new Revision. Refused with 409 while a segment, a rule or a scheduled broadcast tests the field with an operator the new type does not take (`usedBy` names them).
     * @param body Request body for updating a custom field: its key never changes
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPatchRequestInformation(@jakarta.annotation.Nonnull final UpdateCustomFieldInput body) {
        return toPatchRequestInformation(body, null);
    }
    /**
     * Rename a custom field or change its type, by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. The answer&apos;s `ETag` is the new Revision. Refused with 409 while a segment, a rule or a scheduled broadcast tests the field with an operator the new type does not take (`usedBy` names them).
     * @param body Request body for updating a custom field: its key never changes
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPatchRequestInformation(@jakarta.annotation.Nonnull final UpdateCustomFieldInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PatchRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.PATCH, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, PatchRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        requestInfo.setContentFromParsable(requestAdapter, "application/merge-patch+json", body);
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link WithCustomFieldItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithCustomFieldItemRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new WithCustomFieldItemRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetRequestConfiguration extends BaseRequestConfiguration {
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PatchRequestConfiguration extends BaseRequestConfiguration {
    }
}
