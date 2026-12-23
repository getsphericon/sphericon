package com.sphericon.generated.automations.item;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.automations.item.archive.ArchiveRequestBuilder;
import com.sphericon.generated.automations.item.deactivate.DeactivateRequestBuilder;
import com.sphericon.generated.automations.item.enrollments.EnrollmentsRequestBuilder;
import com.sphericon.generated.automations.item.pathpreview.PathPreviewRequestBuilder;
import com.sphericon.generated.automations.item.publish.PublishRequestBuilder;
import com.sphericon.generated.automations.item.report.ReportRequestBuilder;
import com.sphericon.generated.automations.item.revert.RevertRequestBuilder;
import com.sphericon.generated.automations.item.review.ReviewRequestBuilder;
import com.sphericon.generated.automations.item.skippedentries.SkippedEntriesRequestBuilder;
import com.sphericon.generated.automations.item.unarchive.UnarchiveRequestBuilder;
import com.sphericon.generated.models.AutomationResource;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.UpdateAutomationInput;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /automations/{automationId}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WithAutomationItemRequestBuilder extends BaseRequestBuilder {
    /**
     * The archive property
     * @return a {@link ArchiveRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ArchiveRequestBuilder archive() {
        return new ArchiveRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The deactivate property
     * @return a {@link DeactivateRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public DeactivateRequestBuilder deactivate() {
        return new DeactivateRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The enrollments property
     * @return a {@link EnrollmentsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EnrollmentsRequestBuilder enrollments() {
        return new EnrollmentsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The pathPreview property
     * @return a {@link PathPreviewRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public PathPreviewRequestBuilder pathPreview() {
        return new PathPreviewRequestBuilder(pathParameters, requestAdapter);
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
     * The report property
     * @return a {@link ReportRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ReportRequestBuilder report() {
        return new ReportRequestBuilder(pathParameters, requestAdapter);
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
     * The skippedEntries property
     * @return a {@link SkippedEntriesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SkippedEntriesRequestBuilder skippedEntries() {
        return new SkippedEntriesRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The unarchive property
     * @return a {@link UnarchiveRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public UnarchiveRequestBuilder unarchive() {
        return new UnarchiveRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * Instantiates a new {@link WithAutomationItemRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithAutomationItemRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/automations/{automationId}", pathParameters);
    }
    /**
     * Instantiates a new {@link WithAutomationItemRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithAutomationItemRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/automations/{automationId}", rawUrl);
    }
    /**
     * Read an Automation by its id. The answer&apos;s `ETag` is its Revision
     * @return a {@link AutomationResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public AutomationResource get() {
        return get(null);
    }
    /**
     * Read an Automation by its id. The answer&apos;s `ETag` is its Revision
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link AutomationResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public AutomationResource get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, AutomationResource::createFromDiscriminatorValue);
    }
    /**
     * Update an automation: its name, and its definition written to the draft. 409 when the automation is archived. Needs the automations:write scope.
     * @param body Request body for updating an automation. The name changes at once; the trigger, exit andgoal events and the steps write the draft (ADR 0065): omitted fields keep the draft&apos;s, else the liveversion&apos;s, and only publishing makes the draft live.
     * @return a {@link AutomationResource}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public AutomationResource patch(@jakarta.annotation.Nonnull final UpdateAutomationInput body) {
        return patch(body, null);
    }
    /**
     * Update an automation: its name, and its definition written to the draft. 409 when the automation is archived. Needs the automations:write scope.
     * @param body Request body for updating an automation. The name changes at once; the trigger, exit andgoal events and the steps write the draft (ADR 0065): omitted fields keep the draft&apos;s, else the liveversion&apos;s, and only publishing makes the draft live.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link AutomationResource}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public AutomationResource patch(@jakarta.annotation.Nonnull final UpdateAutomationInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PatchRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPatchRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("412", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("428", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, AutomationResource::createFromDiscriminatorValue);
    }
    /**
     * Read an Automation by its id. The answer&apos;s `ETag` is its Revision
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Read an Automation by its id. The answer&apos;s `ETag` is its Revision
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
     * Update an automation: its name, and its definition written to the draft. 409 when the automation is archived. Needs the automations:write scope.
     * @param body Request body for updating an automation. The name changes at once; the trigger, exit andgoal events and the steps write the draft (ADR 0065): omitted fields keep the draft&apos;s, else the liveversion&apos;s, and only publishing makes the draft live.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPatchRequestInformation(@jakarta.annotation.Nonnull final UpdateAutomationInput body) {
        return toPatchRequestInformation(body, null);
    }
    /**
     * Update an automation: its name, and its definition written to the draft. 409 when the automation is archived. Needs the automations:write scope.
     * @param body Request body for updating an automation. The name changes at once; the trigger, exit andgoal events and the steps write the draft (ADR 0065): omitted fields keep the draft&apos;s, else the liveversion&apos;s, and only publishing makes the draft live.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPatchRequestInformation(@jakarta.annotation.Nonnull final UpdateAutomationInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PatchRequestConfiguration> requestConfiguration) {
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
     * @return a {@link WithAutomationItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithAutomationItemRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new WithAutomationItemRequestBuilder(rawUrl, requestAdapter);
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
