package com.sphericon.generated;

import com.microsoft.kiota.ApiClientBuilder;
import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.serialization.FormParseNodeFactory;
import com.microsoft.kiota.serialization.FormSerializationWriterFactory;
import com.microsoft.kiota.serialization.JsonParseNodeFactory;
import com.microsoft.kiota.serialization.JsonSerializationWriterFactory;
import com.microsoft.kiota.serialization.MultipartSerializationWriterFactory;
import com.microsoft.kiota.serialization.ParseNodeFactoryRegistry;
import com.microsoft.kiota.serialization.SerializationWriterFactoryRegistry;
import com.microsoft.kiota.serialization.TextParseNodeFactory;
import com.microsoft.kiota.serialization.TextSerializationWriterFactory;
import com.microsoft.kiota.store.BackingStoreFactory;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import com.sphericon.generated.analytics.AnalyticsRequestBuilder;
import com.sphericon.generated.attention.AttentionRequestBuilder;
import com.sphericon.generated.auditentries.AuditEntriesRequestBuilder;
import com.sphericon.generated.automations.AutomationsRequestBuilder;
import com.sphericon.generated.brandkit.BrandKitRequestBuilder;
import com.sphericon.generated.broadcasts.BroadcastsRequestBuilder;
import com.sphericon.generated.businesseventdeliveries.BusinessEventDeliveriesRequestBuilder;
import com.sphericon.generated.capturedmessages.CapturedMessagesRequestBuilder;
import com.sphericon.generated.confirmations.ConfirmationsRequestBuilder;
import com.sphericon.generated.connections.ConnectionsRequestBuilder;
import com.sphericon.generated.contacts.ContactsRequestBuilder;
import com.sphericon.generated.customfields.CustomFieldsRequestBuilder;
import com.sphericon.generated.destinationlookups.DestinationLookupsRequestBuilder;
import com.sphericon.generated.emailbroadcasts.EmailBroadcastsRequestBuilder;
import com.sphericon.generated.emaillintreports.EmailLintReportsRequestBuilder;
import com.sphericon.generated.emails.EmailsRequestBuilder;
import com.sphericon.generated.engagementtrackingconsents.EngagementTrackingConsentsRequestBuilder;
import com.sphericon.generated.engagementtrackinggrants.EngagementTrackingGrantsRequestBuilder;
import com.sphericon.generated.engagementtrackingrefusals.EngagementTrackingRefusalsRequestBuilder;
import com.sphericon.generated.enrollments.EnrollmentsRequestBuilder;
import com.sphericon.generated.events.EventsRequestBuilder;
import com.sphericon.generated.httpsteppreviews.HttpStepPreviewsRequestBuilder;
import com.sphericon.generated.initialtokens.InitialTokensRequestBuilder;
import com.sphericon.generated.integrations.IntegrationsRequestBuilder;
import com.sphericon.generated.me.MeRequestBuilder;
import com.sphericon.generated.messages.MessagesRequestBuilder;
import com.sphericon.generated.preferencelinks.PreferenceLinksRequestBuilder;
import com.sphericon.generated.privacydataexports.PrivacyDataExportsRequestBuilder;
import com.sphericon.generated.privacyerasures.PrivacyErasuresRequestBuilder;
import com.sphericon.generated.providers.ProvidersRequestBuilder;
import com.sphericon.generated.rules.RulesRequestBuilder;
import com.sphericon.generated.segments.SegmentsRequestBuilder;
import com.sphericon.generated.sendingdomains.SendingDomainsRequestBuilder;
import com.sphericon.generated.smsbroadcasts.SmsBroadcastsRequestBuilder;
import com.sphericon.generated.suppressions.SuppressionsRequestBuilder;
import com.sphericon.generated.tags.TagsRequestBuilder;
import com.sphericon.generated.telegrambroadcasts.TelegramBroadcastsRequestBuilder;
import com.sphericon.generated.templates.TemplatesRequestBuilder;
import com.sphericon.generated.tokens.TokensRequestBuilder;
import com.sphericon.generated.topics.TopicsRequestBuilder;
import com.sphericon.generated.trackingdomains.TrackingDomainsRequestBuilder;
import com.sphericon.generated.unsubscribelifts.UnsubscribeLiftsRequestBuilder;
import com.sphericon.generated.unsubscribes.UnsubscribesRequestBuilder;
import com.sphericon.generated.visitors.VisitorsRequestBuilder;
import com.sphericon.generated.webhookattempts.WebhookAttemptsRequestBuilder;
import com.sphericon.generated.webhooks.WebhooksRequestBuilder;
import com.sphericon.generated.workspace.WorkspaceRequestBuilder;
import java.util.HashMap;
import java.util.Objects;
/**
 * The main entry point of the SDK, exposes the configuration and the fluent API.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ApiClient extends BaseRequestBuilder {
    /**
     * The analytics property
     * @return a {@link AnalyticsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public AnalyticsRequestBuilder analytics() {
        return new AnalyticsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The attention property
     * @return a {@link AttentionRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public AttentionRequestBuilder attention() {
        return new AttentionRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The auditEntries property
     * @return a {@link AuditEntriesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public AuditEntriesRequestBuilder auditEntries() {
        return new AuditEntriesRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The automations property
     * @return a {@link AutomationsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public AutomationsRequestBuilder automations() {
        return new AutomationsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The brandKit property
     * @return a {@link BrandKitRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public BrandKitRequestBuilder brandKit() {
        return new BrandKitRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The broadcasts property
     * @return a {@link BroadcastsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public BroadcastsRequestBuilder broadcasts() {
        return new BroadcastsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The businessEventDeliveries property
     * @return a {@link BusinessEventDeliveriesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public BusinessEventDeliveriesRequestBuilder businessEventDeliveries() {
        return new BusinessEventDeliveriesRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The capturedMessages property
     * @return a {@link CapturedMessagesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public CapturedMessagesRequestBuilder capturedMessages() {
        return new CapturedMessagesRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The confirmations property
     * @return a {@link ConfirmationsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ConfirmationsRequestBuilder confirmations() {
        return new ConfirmationsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The connections property
     * @return a {@link ConnectionsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ConnectionsRequestBuilder connections() {
        return new ConnectionsRequestBuilder(pathParameters, requestAdapter);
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
     * The customFields property
     * @return a {@link CustomFieldsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public CustomFieldsRequestBuilder customFields() {
        return new CustomFieldsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The destinationLookups property
     * @return a {@link DestinationLookupsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public DestinationLookupsRequestBuilder destinationLookups() {
        return new DestinationLookupsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The emailBroadcasts property
     * @return a {@link EmailBroadcastsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EmailBroadcastsRequestBuilder emailBroadcasts() {
        return new EmailBroadcastsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The emailLintReports property
     * @return a {@link EmailLintReportsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EmailLintReportsRequestBuilder emailLintReports() {
        return new EmailLintReportsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The emails property
     * @return a {@link EmailsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EmailsRequestBuilder emails() {
        return new EmailsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The engagementTrackingConsents property
     * @return a {@link EngagementTrackingConsentsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EngagementTrackingConsentsRequestBuilder engagementTrackingConsents() {
        return new EngagementTrackingConsentsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The engagementTrackingGrants property
     * @return a {@link EngagementTrackingGrantsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EngagementTrackingGrantsRequestBuilder engagementTrackingGrants() {
        return new EngagementTrackingGrantsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The engagementTrackingRefusals property
     * @return a {@link EngagementTrackingRefusalsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EngagementTrackingRefusalsRequestBuilder engagementTrackingRefusals() {
        return new EngagementTrackingRefusalsRequestBuilder(pathParameters, requestAdapter);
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
     * The events property
     * @return a {@link EventsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EventsRequestBuilder events() {
        return new EventsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The httpStepPreviews property
     * @return a {@link HttpStepPreviewsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public HttpStepPreviewsRequestBuilder httpStepPreviews() {
        return new HttpStepPreviewsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The initialTokens property
     * @return a {@link InitialTokensRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public InitialTokensRequestBuilder initialTokens() {
        return new InitialTokensRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The integrations property
     * @return a {@link IntegrationsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public IntegrationsRequestBuilder integrations() {
        return new IntegrationsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The me property
     * @return a {@link MeRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public MeRequestBuilder me() {
        return new MeRequestBuilder(pathParameters, requestAdapter);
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
     * The preferenceLinks property
     * @return a {@link PreferenceLinksRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public PreferenceLinksRequestBuilder preferenceLinks() {
        return new PreferenceLinksRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The privacyDataExports property
     * @return a {@link PrivacyDataExportsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public PrivacyDataExportsRequestBuilder privacyDataExports() {
        return new PrivacyDataExportsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The privacyErasures property
     * @return a {@link PrivacyErasuresRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public PrivacyErasuresRequestBuilder privacyErasures() {
        return new PrivacyErasuresRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The providers property
     * @return a {@link ProvidersRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ProvidersRequestBuilder providers() {
        return new ProvidersRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The rules property
     * @return a {@link RulesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public RulesRequestBuilder rules() {
        return new RulesRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The segments property
     * @return a {@link SegmentsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SegmentsRequestBuilder segments() {
        return new SegmentsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The sendingDomains property
     * @return a {@link SendingDomainsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SendingDomainsRequestBuilder sendingDomains() {
        return new SendingDomainsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The smsBroadcasts property
     * @return a {@link SmsBroadcastsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SmsBroadcastsRequestBuilder smsBroadcasts() {
        return new SmsBroadcastsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The suppressions property
     * @return a {@link SuppressionsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SuppressionsRequestBuilder suppressions() {
        return new SuppressionsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The tags property
     * @return a {@link TagsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public TagsRequestBuilder tags() {
        return new TagsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The telegramBroadcasts property
     * @return a {@link TelegramBroadcastsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public TelegramBroadcastsRequestBuilder telegramBroadcasts() {
        return new TelegramBroadcastsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The templates property
     * @return a {@link TemplatesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public TemplatesRequestBuilder templates() {
        return new TemplatesRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The tokens property
     * @return a {@link TokensRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public TokensRequestBuilder tokens() {
        return new TokensRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The topics property
     * @return a {@link TopicsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public TopicsRequestBuilder topics() {
        return new TopicsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The trackingDomains property
     * @return a {@link TrackingDomainsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public TrackingDomainsRequestBuilder trackingDomains() {
        return new TrackingDomainsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The unsubscribeLifts property
     * @return a {@link UnsubscribeLiftsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public UnsubscribeLiftsRequestBuilder unsubscribeLifts() {
        return new UnsubscribeLiftsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The unsubscribes property
     * @return a {@link UnsubscribesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public UnsubscribesRequestBuilder unsubscribes() {
        return new UnsubscribesRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The visitors property
     * @return a {@link VisitorsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public VisitorsRequestBuilder visitors() {
        return new VisitorsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The webhookAttempts property
     * @return a {@link WebhookAttemptsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WebhookAttemptsRequestBuilder webhookAttempts() {
        return new WebhookAttemptsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The webhooks property
     * @return a {@link WebhooksRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WebhooksRequestBuilder webhooks() {
        return new WebhooksRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The workspace property
     * @return a {@link WorkspaceRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WorkspaceRequestBuilder workspace() {
        return new WorkspaceRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * Instantiates a new {@link ApiClient} and sets the default values.
     * @param backingStore The backing store to use for the models.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ApiClient(@jakarta.annotation.Nonnull final RequestAdapter requestAdapter, @jakarta.annotation.Nullable final BackingStoreFactory backingStore) {
        super(requestAdapter, "{+baseurl}");
        this.pathParameters = new HashMap<>();
        ApiClientBuilder.registerDefaultSerializer(() -> new JsonSerializationWriterFactory());
        ApiClientBuilder.registerDefaultSerializer(() -> new TextSerializationWriterFactory());
        ApiClientBuilder.registerDefaultSerializer(() -> new FormSerializationWriterFactory());
        ApiClientBuilder.registerDefaultSerializer(() -> new MultipartSerializationWriterFactory());
        ApiClientBuilder.registerDefaultDeserializer(() -> new JsonParseNodeFactory());
        ApiClientBuilder.registerDefaultDeserializer(() -> new FormParseNodeFactory());
        ApiClientBuilder.registerDefaultDeserializer(() -> new TextParseNodeFactory());
        if (requestAdapter.getBaseUrl() == null || requestAdapter.getBaseUrl().isEmpty()) {
            requestAdapter.setBaseUrl("http://localhost:3000/api");
        }
        pathParameters.put("baseurl", requestAdapter.getBaseUrl());
        this.requestAdapter.enableBackingStore(backingStore);
    }
}
