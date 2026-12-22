package com.sphericon.generated.rules.item;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.RuleResource;
import com.sphericon.generated.models.UpdateRuleInput;
import com.sphericon.generated.rules.item.deactivate.DeactivateRequestBuilder;
import com.sphericon.generated.rules.item.firingpreviews.FiringPreviewsRequestBuilder;
import com.sphericon.generated.rules.item.firings.FiringsRequestBuilder;
import com.sphericon.generated.rules.item.publish.PublishRequestBuilder;
import com.sphericon.generated.rules.item.revert.RevertRequestBuilder;
import com.sphericon.generated.rules.item.review.ReviewRequestBuilder;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /rules/{ruleId}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WithRuleItemRequestBuilder extends BaseRequestBuilder {
    /**
     * The deactivate property
     * @return a {@link DeactivateRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public DeactivateRequestBuilder deactivate() {
        return new DeactivateRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The firingPreviews property
     * @return a {@link FiringPreviewsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public FiringPreviewsRequestBuilder firingPreviews() {
        return new FiringPreviewsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The firings property
     * @return a {@link FiringsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public FiringsRequestBuilder firings() {
        return new FiringsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The publish property
     * @return a {@link PublishRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public PublishRequestBuilder publish() {
        return new PublishRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The revert property
     * @return a {@link RevertRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public RevertRequestBuilder revert() {
        return new RevertRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The review property
     * @return a {@link ReviewRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ReviewRequestBuilder review() {
        return new ReviewRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * Instantiates a new {@link WithRuleItemRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithRuleItemRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/rules/{ruleId}", pathParameters);
    }
    /**
     * Instantiates a new {@link WithRuleItemRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithRuleItemRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/rules/{ruleId}", rawUrl);
    }
    /**
     * Delete a resource
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    public void delete() {
        delete(null);
    }
    /**
     * Delete a resource
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    public void delete(@jakarta.annotation.Nullable final java.util.function.Consumer<DeleteRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toDeleteRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        this.requestAdapter.sendPrimitive(requestInfo, errorMapping, Void.class);
    }
    /**
     * Get a resource by ID. The answer&apos;s `ETag` is its Revision
     * @return a {@link RuleResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public RuleResource get() {
        return get(null);
    }
    /**
     * Get a resource by ID. The answer&apos;s `ETag` is its Revision
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RuleResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public RuleResource get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, RuleResource::createFromDiscriminatorValue);
    }
    /**
     * Update a resource by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its valueand `null` clears it. Requires `If-Match`. The answer&apos;s `ETag` is the new Revision
     * @param body Request body for updating a Rule. The name is the Rule&apos;s own; the Trigger events, condition and Actions write the draft, and the ones left out keep the draft&apos;s, else the live version&apos;s.
     * @return a {@link RuleResource}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public RuleResource patch(@jakarta.annotation.Nonnull final UpdateRuleInput body) {
        return patch(body, null);
    }
    /**
     * Update a resource by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its valueand `null` clears it. Requires `If-Match`. The answer&apos;s `ETag` is the new Revision
     * @param body Request body for updating a Rule. The name is the Rule&apos;s own; the Trigger events, condition and Actions write the draft, and the ones left out keep the draft&apos;s, else the live version&apos;s.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RuleResource}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public RuleResource patch(@jakarta.annotation.Nonnull final UpdateRuleInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PatchRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPatchRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("412", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("428", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, RuleResource::createFromDiscriminatorValue);
    }
    /**
     * Delete a resource
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toDeleteRequestInformation() {
        return toDeleteRequestInformation(null);
    }
    /**
     * Delete a resource
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toDeleteRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<DeleteRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.DELETE, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, DeleteRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/problem+json");
        return requestInfo;
    }
    /**
     * Get a resource by ID. The answer&apos;s `ETag` is its Revision
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Get a resource by ID. The answer&apos;s `ETag` is its Revision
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
     * Update a resource by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its valueand `null` clears it. Requires `If-Match`. The answer&apos;s `ETag` is the new Revision
     * @param body Request body for updating a Rule. The name is the Rule&apos;s own; the Trigger events, condition and Actions write the draft, and the ones left out keep the draft&apos;s, else the live version&apos;s.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPatchRequestInformation(@jakarta.annotation.Nonnull final UpdateRuleInput body) {
        return toPatchRequestInformation(body, null);
    }
    /**
     * Update a resource by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its valueand `null` clears it. Requires `If-Match`. The answer&apos;s `ETag` is the new Revision
     * @param body Request body for updating a Rule. The name is the Rule&apos;s own; the Trigger events, condition and Actions write the draft, and the ones left out keep the draft&apos;s, else the live version&apos;s.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPatchRequestInformation(@jakarta.annotation.Nonnull final UpdateRuleInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PatchRequestConfiguration> requestConfiguration) {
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
     * @return a {@link WithRuleItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithRuleItemRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new WithRuleItemRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class DeleteRequestConfiguration extends BaseRequestConfiguration {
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
