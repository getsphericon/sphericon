package com.sphericon.generated.emails;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.emails.lint.LintRequestBuilder;
import com.sphericon.generated.emails.schema.SchemaRequestBuilder;
import com.sphericon.generated.models.MessageResource;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.SendTransactionalEmailInput;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /emails
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EmailsRequestBuilder extends BaseRequestBuilder {
    /**
     * The lint property
     * @return a {@link LintRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public LintRequestBuilder lint() {
        return new LintRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The schema property
     * @return a {@link SchemaRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SchemaRequestBuilder schema() {
        return new SchemaRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * Instantiates a new {@link EmailsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public EmailsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/emails", pathParameters);
    }
    /**
     * Instantiates a new {@link EmailsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public EmailsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/emails", rawUrl);
    }
    /**
     * Send a transactional email and answer `202` with the Message once the send is made, notqueued: the answer holds the delivery the provider&apos;s answer gave, and `GET /messages/{messageId}`reads it again as it moves. The referenced Template&apos;s currentcontent is rendered with the supplied variables at send time. Respects the workspaceSuppression list (a suppressed destination answers a Message with status `skipped` and`skippedReason` `suppressed`) but not marketing Unsubscribe  transactional mail carries nosending source.Supply an `Idempotency-Key` to make retries safe: a repeated key answers with the Messagethe first request made (its recorded answer, or its current state when the answer was lostafter the send) and sends no second email, a key whose first request is still in flightreturns `409`, and a key repeated with a different body returns `422`. A request without akey sends each time.A provider that did not take the message answers `503`: nothing was sent and the send is notqueued, so send it again; the key is freed for that retry.
     * @param body Send a single transactional email by rendering a referenced template.
     * @return a {@link MessageResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public MessageResource post(@jakarta.annotation.Nonnull final SendTransactionalEmailInput body) {
        return post(body, null);
    }
    /**
     * Send a transactional email and answer `202` with the Message once the send is made, notqueued: the answer holds the delivery the provider&apos;s answer gave, and `GET /messages/{messageId}`reads it again as it moves. The referenced Template&apos;s currentcontent is rendered with the supplied variables at send time. Respects the workspaceSuppression list (a suppressed destination answers a Message with status `skipped` and`skippedReason` `suppressed`) but not marketing Unsubscribe  transactional mail carries nosending source.Supply an `Idempotency-Key` to make retries safe: a repeated key answers with the Messagethe first request made (its recorded answer, or its current state when the answer was lostafter the send) and sends no second email, a key whose first request is still in flightreturns `409`, and a key repeated with a different body returns `422`. A request without akey sends each time.A provider that did not take the message answers `503`: nothing was sent and the send is notqueued, so send it again; the key is freed for that retry.
     * @param body Send a single transactional email by rendering a referenced template.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link MessageResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public MessageResource post(@jakarta.annotation.Nonnull final SendTransactionalEmailInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, MessageResource::createFromDiscriminatorValue);
    }
    /**
     * Send a transactional email and answer `202` with the Message once the send is made, notqueued: the answer holds the delivery the provider&apos;s answer gave, and `GET /messages/{messageId}`reads it again as it moves. The referenced Template&apos;s currentcontent is rendered with the supplied variables at send time. Respects the workspaceSuppression list (a suppressed destination answers a Message with status `skipped` and`skippedReason` `suppressed`) but not marketing Unsubscribe  transactional mail carries nosending source.Supply an `Idempotency-Key` to make retries safe: a repeated key answers with the Messagethe first request made (its recorded answer, or its current state when the answer was lostafter the send) and sends no second email, a key whose first request is still in flightreturns `409`, and a key repeated with a different body returns `422`. A request without akey sends each time.A provider that did not take the message answers `503`: nothing was sent and the send is notqueued, so send it again; the key is freed for that retry.
     * @param body Send a single transactional email by rendering a referenced template.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final SendTransactionalEmailInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Send a transactional email and answer `202` with the Message once the send is made, notqueued: the answer holds the delivery the provider&apos;s answer gave, and `GET /messages/{messageId}`reads it again as it moves. The referenced Template&apos;s currentcontent is rendered with the supplied variables at send time. Respects the workspaceSuppression list (a suppressed destination answers a Message with status `skipped` and`skippedReason` `suppressed`) but not marketing Unsubscribe  transactional mail carries nosending source.Supply an `Idempotency-Key` to make retries safe: a repeated key answers with the Messagethe first request made (its recorded answer, or its current state when the answer was lostafter the send) and sends no second email, a key whose first request is still in flightreturns `409`, and a key repeated with a different body returns `422`. A request without akey sends each time.A provider that did not take the message answers `503`: nothing was sent and the send is notqueued, so send it again; the key is freed for that retry.
     * @param body Send a single transactional email by rendering a referenced template.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final SendTransactionalEmailInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link EmailsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EmailsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new EmailsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
