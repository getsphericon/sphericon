package com.sphericon.generated.automations.item.publish;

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
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /automations/{automationId}/publish
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class PublishRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link PublishRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public PublishRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/automations/{automationId}/publish", pathParameters);
    }
    /**
     * Instantiates a new {@link PublishRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public PublishRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/automations/{automationId}/publish", rawUrl);
    }
    /**
     * Publish an automation, conditional on `If-Match` (`428` without it, `412` when the automation has moved): the draft becomes live and the automation active, enrolling contacts; with no draft, the live version is resumed. 409 with neither, and 409 when any send step of the version going live sends through an integration that cannot send (disabled, archived, of another channel, or no default for the step&apos;s channel): a draft may name such an integration, only publishing it is refused. 409 for an archived automation too, and 409 postal_address_required when the version has an email send step and the Workspace has no postal address (`postalAddress` of `GET /workspace`, set only in the console, ADR 0156), and 409 consent_statement_required when the version has an email send step and `consentStatementRequired` of `GET /workspace` is true (stated only in the console, ADR 0268). 409 unverified_from when a send step sends from a From on no verified sending domain (ADR 0233): a step has none of its own, so it is its integration&apos;s, and the detail names the integration and the From; a step through a test inbox is never refused. Needs the automations:publish scope.
     * @return a {@link AutomationResource}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public AutomationResource post() {
        return post(null);
    }
    /**
     * Publish an automation, conditional on `If-Match` (`428` without it, `412` when the automation has moved): the draft becomes live and the automation active, enrolling contacts; with no draft, the live version is resumed. 409 with neither, and 409 when any send step of the version going live sends through an integration that cannot send (disabled, archived, of another channel, or no default for the step&apos;s channel): a draft may name such an integration, only publishing it is refused. 409 for an archived automation too, and 409 postal_address_required when the version has an email send step and the Workspace has no postal address (`postalAddress` of `GET /workspace`, set only in the console, ADR 0156), and 409 consent_statement_required when the version has an email send step and `consentStatementRequired` of `GET /workspace` is true (stated only in the console, ADR 0268). 409 unverified_from when a send step sends from a From on no verified sending domain (ADR 0233): a step has none of its own, so it is its integration&apos;s, and the detail names the integration and the From; a step through a test inbox is never refused. Needs the automations:publish scope.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link AutomationResource}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public AutomationResource post(@jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toPostRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("412", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("428", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, AutomationResource::createFromDiscriminatorValue);
    }
    /**
     * Publish an automation, conditional on `If-Match` (`428` without it, `412` when the automation has moved): the draft becomes live and the automation active, enrolling contacts; with no draft, the live version is resumed. 409 with neither, and 409 when any send step of the version going live sends through an integration that cannot send (disabled, archived, of another channel, or no default for the step&apos;s channel): a draft may name such an integration, only publishing it is refused. 409 for an archived automation too, and 409 postal_address_required when the version has an email send step and the Workspace has no postal address (`postalAddress` of `GET /workspace`, set only in the console, ADR 0156), and 409 consent_statement_required when the version has an email send step and `consentStatementRequired` of `GET /workspace` is true (stated only in the console, ADR 0268). 409 unverified_from when a send step sends from a From on no verified sending domain (ADR 0233): a step has none of its own, so it is its integration&apos;s, and the detail names the integration and the From; a step through a test inbox is never refused. Needs the automations:publish scope.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation() {
        return toPostRequestInformation(null);
    }
    /**
     * Publish an automation, conditional on `If-Match` (`428` without it, `412` when the automation has moved): the draft becomes live and the automation active, enrolling contacts; with no draft, the live version is resumed. 409 with neither, and 409 when any send step of the version going live sends through an integration that cannot send (disabled, archived, of another channel, or no default for the step&apos;s channel): a draft may name such an integration, only publishing it is refused. 409 for an archived automation too, and 409 postal_address_required when the version has an email send step and the Workspace has no postal address (`postalAddress` of `GET /workspace`, set only in the console, ADR 0156), and 409 consent_statement_required when the version has an email send step and `consentStatementRequired` of `GET /workspace` is true (stated only in the console, ADR 0268). 409 unverified_from when a send step sends from a From on no verified sending domain (ADR 0233): a step has none of its own, so it is its integration&apos;s, and the detail names the integration and the From; a step through a test inbox is never refused. Needs the automations:publish scope.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.POST, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, PostRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link PublishRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public PublishRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new PublishRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
