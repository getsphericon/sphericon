<?php

namespace Sphericon\Generated;

use Microsoft\Kiota\Abstractions\ApiClientBuilder;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactory;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Serialization\Form\FormParseNodeFactory;
use Microsoft\Kiota\Serialization\Form\FormSerializationWriterFactory;
use Microsoft\Kiota\Serialization\Json\JsonParseNodeFactory;
use Microsoft\Kiota\Serialization\Json\JsonSerializationWriterFactory;
use Microsoft\Kiota\Serialization\Multipart\MultipartSerializationWriterFactory;
use Microsoft\Kiota\Serialization\Text\TextParseNodeFactory;
use Microsoft\Kiota\Serialization\Text\TextSerializationWriterFactory;
use Sphericon\Generated\Analytics\AnalyticsRequestBuilder;
use Sphericon\Generated\Attention\AttentionRequestBuilder;
use Sphericon\Generated\AuditEntries\AuditEntriesRequestBuilder;
use Sphericon\Generated\Automations\AutomationsRequestBuilder;
use Sphericon\Generated\BrandKit\BrandKitRequestBuilder;
use Sphericon\Generated\Broadcasts\BroadcastsRequestBuilder;
use Sphericon\Generated\BusinessEventDeliveries\BusinessEventDeliveriesRequestBuilder;
use Sphericon\Generated\CapturedMessages\CapturedMessagesRequestBuilder;
use Sphericon\Generated\Confirmations\ConfirmationsRequestBuilder;
use Sphericon\Generated\Connections\ConnectionsRequestBuilder;
use Sphericon\Generated\Contacts\ContactsRequestBuilder;
use Sphericon\Generated\CustomFields\CustomFieldsRequestBuilder;
use Sphericon\Generated\DestinationLookups\DestinationLookupsRequestBuilder;
use Sphericon\Generated\EmailBroadcasts\EmailBroadcastsRequestBuilder;
use Sphericon\Generated\EmailLintReports\EmailLintReportsRequestBuilder;
use Sphericon\Generated\Emails\EmailsRequestBuilder;
use Sphericon\Generated\EngagementTrackingConsents\EngagementTrackingConsentsRequestBuilder;
use Sphericon\Generated\EngagementTrackingGrants\EngagementTrackingGrantsRequestBuilder;
use Sphericon\Generated\EngagementTrackingRefusals\EngagementTrackingRefusalsRequestBuilder;
use Sphericon\Generated\Enrollments\EnrollmentsRequestBuilder;
use Sphericon\Generated\Events\EventsRequestBuilder;
use Sphericon\Generated\HttpStepPreviews\HttpStepPreviewsRequestBuilder;
use Sphericon\Generated\InitialTokens\InitialTokensRequestBuilder;
use Sphericon\Generated\Integrations\IntegrationsRequestBuilder;
use Sphericon\Generated\Me\MeRequestBuilder;
use Sphericon\Generated\Messages\MessagesRequestBuilder;
use Sphericon\Generated\PreferenceLinks\PreferenceLinksRequestBuilder;
use Sphericon\Generated\PrivacyDataExports\PrivacyDataExportsRequestBuilder;
use Sphericon\Generated\PrivacyErasures\PrivacyErasuresRequestBuilder;
use Sphericon\Generated\Providers\ProvidersRequestBuilder;
use Sphericon\Generated\Rules\RulesRequestBuilder;
use Sphericon\Generated\Segments\SegmentsRequestBuilder;
use Sphericon\Generated\SendingDomains\SendingDomainsRequestBuilder;
use Sphericon\Generated\SmsBroadcasts\SmsBroadcastsRequestBuilder;
use Sphericon\Generated\Suppressions\SuppressionsRequestBuilder;
use Sphericon\Generated\Tags\TagsRequestBuilder;
use Sphericon\Generated\TelegramBroadcasts\TelegramBroadcastsRequestBuilder;
use Sphericon\Generated\Templates\TemplatesRequestBuilder;
use Sphericon\Generated\Tokens\TokensRequestBuilder;
use Sphericon\Generated\Topics\TopicsRequestBuilder;
use Sphericon\Generated\TrackingDomains\TrackingDomainsRequestBuilder;
use Sphericon\Generated\UnsubscribeLifts\UnsubscribeLiftsRequestBuilder;
use Sphericon\Generated\Unsubscribes\UnsubscribesRequestBuilder;
use Sphericon\Generated\Visitors\VisitorsRequestBuilder;
use Sphericon\Generated\WebhookAttempts\WebhookAttemptsRequestBuilder;
use Sphericon\Generated\Webhooks\WebhooksRequestBuilder;
use Sphericon\Generated\Workspace\WorkspaceRequestBuilder;

/**
 * The main entry point of the SDK, exposes the configuration and the fluent API.
*/
class ApiClient extends BaseRequestBuilder 
{
    /**
     * The analytics property
    */
    public function analytics(): AnalyticsRequestBuilder {
        return new AnalyticsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The attention property
    */
    public function attention(): AttentionRequestBuilder {
        return new AttentionRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The auditEntries property
    */
    public function auditEntries(): AuditEntriesRequestBuilder {
        return new AuditEntriesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The automations property
    */
    public function automations(): AutomationsRequestBuilder {
        return new AutomationsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The brandKit property
    */
    public function brandKit(): BrandKitRequestBuilder {
        return new BrandKitRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The broadcasts property
    */
    public function broadcasts(): BroadcastsRequestBuilder {
        return new BroadcastsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The businessEventDeliveries property
    */
    public function businessEventDeliveries(): BusinessEventDeliveriesRequestBuilder {
        return new BusinessEventDeliveriesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The capturedMessages property
    */
    public function capturedMessages(): CapturedMessagesRequestBuilder {
        return new CapturedMessagesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The confirmations property
    */
    public function confirmations(): ConfirmationsRequestBuilder {
        return new ConfirmationsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The connections property
    */
    public function connections(): ConnectionsRequestBuilder {
        return new ConnectionsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The contacts property
    */
    public function contacts(): ContactsRequestBuilder {
        return new ContactsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The customFields property
    */
    public function customFields(): CustomFieldsRequestBuilder {
        return new CustomFieldsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The destinationLookups property
    */
    public function destinationLookups(): DestinationLookupsRequestBuilder {
        return new DestinationLookupsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The emailBroadcasts property
    */
    public function emailBroadcasts(): EmailBroadcastsRequestBuilder {
        return new EmailBroadcastsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The emailLintReports property
    */
    public function emailLintReports(): EmailLintReportsRequestBuilder {
        return new EmailLintReportsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The emails property
    */
    public function emails(): EmailsRequestBuilder {
        return new EmailsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The engagementTrackingConsents property
    */
    public function engagementTrackingConsents(): EngagementTrackingConsentsRequestBuilder {
        return new EngagementTrackingConsentsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The engagementTrackingGrants property
    */
    public function engagementTrackingGrants(): EngagementTrackingGrantsRequestBuilder {
        return new EngagementTrackingGrantsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The engagementTrackingRefusals property
    */
    public function engagementTrackingRefusals(): EngagementTrackingRefusalsRequestBuilder {
        return new EngagementTrackingRefusalsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The enrollments property
    */
    public function enrollments(): EnrollmentsRequestBuilder {
        return new EnrollmentsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The events property
    */
    public function events(): EventsRequestBuilder {
        return new EventsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The httpStepPreviews property
    */
    public function httpStepPreviews(): HttpStepPreviewsRequestBuilder {
        return new HttpStepPreviewsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The initialTokens property
    */
    public function initialTokens(): InitialTokensRequestBuilder {
        return new InitialTokensRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The integrations property
    */
    public function integrations(): IntegrationsRequestBuilder {
        return new IntegrationsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The me property
    */
    public function me(): MeRequestBuilder {
        return new MeRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The messages property
    */
    public function messages(): MessagesRequestBuilder {
        return new MessagesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The preferenceLinks property
    */
    public function preferenceLinks(): PreferenceLinksRequestBuilder {
        return new PreferenceLinksRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The privacyDataExports property
    */
    public function privacyDataExports(): PrivacyDataExportsRequestBuilder {
        return new PrivacyDataExportsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The privacyErasures property
    */
    public function privacyErasures(): PrivacyErasuresRequestBuilder {
        return new PrivacyErasuresRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The providers property
    */
    public function providers(): ProvidersRequestBuilder {
        return new ProvidersRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The rules property
    */
    public function rules(): RulesRequestBuilder {
        return new RulesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The segments property
    */
    public function segments(): SegmentsRequestBuilder {
        return new SegmentsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The sendingDomains property
    */
    public function sendingDomains(): SendingDomainsRequestBuilder {
        return new SendingDomainsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The smsBroadcasts property
    */
    public function smsBroadcasts(): SmsBroadcastsRequestBuilder {
        return new SmsBroadcastsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The suppressions property
    */
    public function suppressions(): SuppressionsRequestBuilder {
        return new SuppressionsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The tags property
    */
    public function tags(): TagsRequestBuilder {
        return new TagsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The telegramBroadcasts property
    */
    public function telegramBroadcasts(): TelegramBroadcastsRequestBuilder {
        return new TelegramBroadcastsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The templates property
    */
    public function templates(): TemplatesRequestBuilder {
        return new TemplatesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The tokens property
    */
    public function tokens(): TokensRequestBuilder {
        return new TokensRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The topics property
    */
    public function topics(): TopicsRequestBuilder {
        return new TopicsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The trackingDomains property
    */
    public function trackingDomains(): TrackingDomainsRequestBuilder {
        return new TrackingDomainsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The unsubscribeLifts property
    */
    public function unsubscribeLifts(): UnsubscribeLiftsRequestBuilder {
        return new UnsubscribeLiftsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The unsubscribes property
    */
    public function unsubscribes(): UnsubscribesRequestBuilder {
        return new UnsubscribesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The visitors property
    */
    public function visitors(): VisitorsRequestBuilder {
        return new VisitorsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The webhookAttempts property
    */
    public function webhookAttempts(): WebhookAttemptsRequestBuilder {
        return new WebhookAttemptsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The webhooks property
    */
    public function webhooks(): WebhooksRequestBuilder {
        return new WebhooksRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The workspace property
    */
    public function workspace(): WorkspaceRequestBuilder {
        return new WorkspaceRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Instantiates a new ApiClient and sets the default values.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
     * @param BackingStoreFactory|null $backingStore The backing store to use for the models.
    */
    public function __construct(RequestAdapter $requestAdapter, ?BackingStoreFactory $backingStore = null) {
        parent::__construct($requestAdapter, [], '{+baseurl}');
        ApiClientBuilder::registerDefaultSerializer(JsonSerializationWriterFactory::class);
        ApiClientBuilder::registerDefaultSerializer(TextSerializationWriterFactory::class);
        ApiClientBuilder::registerDefaultSerializer(FormSerializationWriterFactory::class);
        ApiClientBuilder::registerDefaultSerializer(MultipartSerializationWriterFactory::class);
        ApiClientBuilder::registerDefaultDeserializer(JsonParseNodeFactory::class);
        ApiClientBuilder::registerDefaultDeserializer(TextParseNodeFactory::class);
        ApiClientBuilder::registerDefaultDeserializer(FormParseNodeFactory::class);
        if (empty($this->requestAdapter->getBaseUrl())) {
            $this->requestAdapter->setBaseUrl('http://localhost:3000/api');
        }
        $this->pathParameters['baseurl'] = $this->requestAdapter->getBaseUrl();
        $this->requestAdapter->enableBackingStore($backingStore ?? BackingStoreFactorySingleton::getInstance());
    }

}
