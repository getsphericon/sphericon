package com.sphericon.generated.automations.item.revert;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.AutomationResource;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.RevisionInput;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /automations/{automation-id}/revert
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class RevertRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link RevertRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public RevertRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/automations/{automation%2Did}/revert", pathParameters);
    }
    /**
     * Instantiates a new {@link RevertRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public RevertRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/automations/{automation%2Did}/revert", rawUrl);
    }
    /**
     * Drop the draft: the live version is again the latest. 409 when there is no draft or nothing is live, or when the automation is archived. Needs the automations:write scope.
     * @param body The body of an editor&apos;s operation on stored content (Publish, Revert): the revision of what theeditor shows (ADR 0119)
     * @return a {@link AutomationResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public AutomationResource post(@jakarta.annotation.Nonnull final RevisionInput body) {
        return post(body, null);
    }
    /**
     * Drop the draft: the live version is again the latest. 409 when there is no draft or nothing is live, or when the automation is archived. Needs the automations:write scope.
     * @param body The body of an editor&apos;s operation on stored content (Publish, Revert): the revision of what theeditor shows (ADR 0119)
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link AutomationResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public AutomationResource post(@jakarta.annotation.Nonnull final RevisionInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, AutomationResource::createFromDiscriminatorValue);
    }
    /**
     * Drop the draft: the live version is again the latest. 409 when there is no draft or nothing is live, or when the automation is archived. Needs the automations:write scope.
     * @param body The body of an editor&apos;s operation on stored content (Publish, Revert): the revision of what theeditor shows (ADR 0119)
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final RevisionInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Drop the draft: the live version is again the latest. 409 when there is no draft or nothing is live, or when the automation is archived. Needs the automations:write scope.
     * @param body The body of an editor&apos;s operation on stored content (Publish, Revert): the revision of what theeditor shows (ADR 0119)
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final RevisionInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.POST, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, PostRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        requestInfo.setContentFromParsable(requestAdapter, "application/json", body);
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link RevertRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public RevertRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new RevertRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
