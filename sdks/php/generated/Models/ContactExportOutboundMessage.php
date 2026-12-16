<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Delivery metadata of one outbound message; the rendered message is not included
*/
class ContactExportOutboundMessage implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ContactExportOutboundMessage and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ContactExportOutboundMessage
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ContactExportOutboundMessage {
        return new ContactExportOutboundMessage();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the automationId property value. Automation that produced the message
     * @return EntityId|null
    */
    public function getAutomationId(): ?EntityId {
        $val = $this->getBackingStore()->get('automationId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationId'");
    }

    /**
     * Gets the automationStepId property value. Id of the automation Step that produced the message, the same in every version
     * @return StepId|null
    */
    public function getAutomationStepId(): ?StepId {
        $val = $this->getBackingStore()->get('automationStepId');
        if (is_null($val) || $val instanceof StepId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationStepId'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the bouncedAt property value. When the provider first reported the message bounced
     * @return Timestamp|null
    */
    public function getBouncedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('bouncedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'bouncedAt'");
    }

    /**
     * Gets the broadcastId property value. Broadcast that produced the message
     * @return EntityId|null
    */
    public function getBroadcastId(): ?EntityId {
        $val = $this->getBackingStore()->get('broadcastId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'broadcastId'");
    }

    /**
     * Gets the captured property value. True when the message went through a Test inbox: captured, not delivered
     * @return bool|null
    */
    public function getCaptured(): ?bool {
        $val = $this->getBackingStore()->get('captured');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'captured'");
    }

    /**
     * Gets the channel property value. Channel the message was sent over
     * @return string|null
    */
    public function getChannel(): ?string {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the claimedAt property value. When the send was claimed
     * @return DateTime|null
    */
    public function getClaimedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('claimedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'claimedAt'");
    }

    /**
     * Gets the clickedAt property value. When the contact first clicked a link of the message (a person, not a mail client)
     * @return Timestamp|null
    */
    public function getClickedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('clickedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clickedAt'");
    }

    /**
     * Gets the complainedAt property value. When the provider first reported a spam complaint about the message
     * @return Timestamp|null
    */
    public function getComplainedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('complainedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'complainedAt'");
    }

    /**
     * Gets the contentRefusedAt property value. When the SMS provider refused the message for its content, at send time or in a final delivery report
     * @return Timestamp|null
    */
    public function getContentRefusedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('contentRefusedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contentRefusedAt'");
    }

    /**
     * Gets the createdAt property value. Creation timestamp
     * @return DateTime|null
    */
    public function getCreatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('createdAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createdAt'");
    }

    /**
     * Gets the deliveredAt property value. When the provider first reported the message delivered
     * @return Timestamp|null
    */
    public function getDeliveredAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('deliveredAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'deliveredAt'");
    }

    /**
     * Gets the deliveryState property value. Where the message is in its delivery
     * @return string|null
    */
    public function getDeliveryState(): ?string {
        $val = $this->getBackingStore()->get('deliveryState');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'deliveryState'");
    }

    /**
     * Gets the destination property value. Address the message was sent to
     * @return string|null
    */
    public function getDestination(): ?string {
        $val = $this->getBackingStore()->get('destination');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'destination'");
    }

    /**
     * Gets the destinations property value. Every address a message rendered once for several went to (a Telegram message to thecontact's chats), `destination` among them; null for a message to one
     * @return ContactExportOutboundMessage_destinations|null
    */
    public function getDestinations(): ?ContactExportOutboundMessage_destinations {
        $val = $this->getBackingStore()->get('destinations');
        if (is_null($val) || $val instanceof ContactExportOutboundMessage_destinations) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'destinations'");
    }

    /**
     * Gets the failure property value. What a failed message failed with
     * @return ContactExportOutboundMessage_failure|null
    */
    public function getFailure(): ?ContactExportOutboundMessage_failure {
        $val = $this->getBackingStore()->get('failure');
        if (is_null($val) || $val instanceof ContactExportOutboundMessage_failure) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'failure'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'automationId' => fn(ParseNode $n) => $o->setAutomationId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'automationStepId' => fn(ParseNode $n) => $o->setAutomationStepId($n->getObjectValue([StepId::class, 'createFromDiscriminatorValue'])),
            'bouncedAt' => fn(ParseNode $n) => $o->setBouncedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'broadcastId' => fn(ParseNode $n) => $o->setBroadcastId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'captured' => fn(ParseNode $n) => $o->setCaptured($n->getBooleanValue()),
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getStringValue()),
            'claimedAt' => fn(ParseNode $n) => $o->setClaimedAt($n->getDateTimeValue()),
            'clickedAt' => fn(ParseNode $n) => $o->setClickedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'complainedAt' => fn(ParseNode $n) => $o->setComplainedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'contentRefusedAt' => fn(ParseNode $n) => $o->setContentRefusedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'deliveredAt' => fn(ParseNode $n) => $o->setDeliveredAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'deliveryState' => fn(ParseNode $n) => $o->setDeliveryState($n->getStringValue()),
            'destination' => fn(ParseNode $n) => $o->setDestination($n->getStringValue()),
            'destinations' => fn(ParseNode $n) => $o->setDestinations($n->getObjectValue([ContactExportOutboundMessage_destinations::class, 'createFromDiscriminatorValue'])),
            'failure' => fn(ParseNode $n) => $o->setFailure($n->getObjectValue([ContactExportOutboundMessage_failure::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getStringValue()),
            'openedAt' => fn(ParseNode $n) => $o->setOpenedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'providerMessageId' => fn(ParseNode $n) => $o->setProviderMessageId($n->getObjectValue([ContactExportOutboundMessage_providerMessageId::class, 'createFromDiscriminatorValue'])),
            'sendingDomain' => fn(ParseNode $n) => $o->setSendingDomain($n->getObjectValue([ContactExportOutboundMessage_sendingDomain::class, 'createFromDiscriminatorValue'])),
            'sendingSource' => fn(ParseNode $n) => $o->setSendingSource($n->getObjectValue([SendingSource::class, 'createFromDiscriminatorValue'])),
            'sentAt' => fn(ParseNode $n) => $o->setSentAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'skippedReason' => fn(ParseNode $n) => $o->setSkippedReason($n->getEnumValue(SkippedReason::class)),
            'templateId' => fn(ParseNode $n) => $o->setTemplateId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'tracked' => fn(ParseNode $n) => $o->setTracked($n->getBooleanValue()),
            'trackingDecidedAt' => fn(ParseNode $n) => $o->setTrackingDecidedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'trackingWithdrawnAt' => fn(ParseNode $n) => $o->setTrackingWithdrawnAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'undeliveredAt' => fn(ParseNode $n) => $o->setUndeliveredAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'undeliveredCode' => fn(ParseNode $n) => $o->setUndeliveredCode($n->getObjectValue([ContactExportOutboundMessage_undeliveredCode::class, 'createFromDiscriminatorValue'])),
            'unsubscribedAt' => fn(ParseNode $n) => $o->setUnsubscribedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the id property value. Unique identifier
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the kind property value. What kind of send produced the message
     * @return string|null
    */
    public function getKind(): ?string {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the openedAt property value. When the contact first opened the message (a person, not a mail client)
     * @return Timestamp|null
    */
    public function getOpenedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('openedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'openedAt'");
    }

    /**
     * Gets the providerMessageId property value. The provider's message id
     * @return ContactExportOutboundMessage_providerMessageId|null
    */
    public function getProviderMessageId(): ?ContactExportOutboundMessage_providerMessageId {
        $val = $this->getBackingStore()->get('providerMessageId');
        if (is_null($val) || $val instanceof ContactExportOutboundMessage_providerMessageId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'providerMessageId'");
    }

    /**
     * Gets the sendingDomain property value. Sending domain
     * @return ContactExportOutboundMessage_sendingDomain|null
    */
    public function getSendingDomain(): ?ContactExportOutboundMessage_sendingDomain {
        $val = $this->getBackingStore()->get('sendingDomain');
        if (is_null($val) || $val instanceof ContactExportOutboundMessage_sendingDomain) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingDomain'");
    }

    /**
     * Gets the sendingSource property value. The unsubscribe Sending source; null for a transactional or confirmation message
     * @return SendingSource|null
    */
    public function getSendingSource(): ?SendingSource {
        $val = $this->getBackingStore()->get('sendingSource');
        if (is_null($val) || $val instanceof SendingSource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingSource'");
    }

    /**
     * Gets the sentAt property value. When the message was sent
     * @return Timestamp|null
    */
    public function getSentAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('sentAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sentAt'");
    }

    /**
     * Gets the skippedReason property value. Why a skipped message was skipped
     * @return SkippedReason|null
    */
    public function getSkippedReason(): ?SkippedReason {
        $val = $this->getBackingStore()->get('skippedReason');
        if (is_null($val) || $val instanceof SkippedReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'skippedReason'");
    }

    /**
     * Gets the templateId property value. Template the message was rendered from
     * @return EntityId|null
    */
    public function getTemplateId(): ?EntityId {
        $val = $this->getBackingStore()->get('templateId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'templateId'");
    }

    /**
     * Gets the tracked property value. Whether the message went out tracked: with an open pixel and its links rewritten, or itslinks made Short tracked links (ADR 0120). False for a message no render decided (skippedbefore its render, or not rendered yet)
     * @return bool|null
    */
    public function getTracked(): ?bool {
        $val = $this->getBackingStore()->get('tracked');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'tracked'");
    }

    /**
     * Gets the trackingDecidedAt property value. When a render decided whether the message goes out tracked; null for a message no renderdecided, and for one sent before the moment was recorded, which went out tracked
     * @return Timestamp|null
    */
    public function getTrackingDecidedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('trackingDecidedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'trackingDecidedAt'");
    }

    /**
     * Gets the trackingWithdrawnAt property value. When the message's tracking was withdrawn (a refusal of the contact's, or the Workspace'sdefault turned to `dont_track`); null while it was not
     * @return Timestamp|null
    */
    public function getTrackingWithdrawnAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('trackingWithdrawnAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'trackingWithdrawnAt'");
    }

    /**
     * Gets the undeliveredAt property value. When the provider reported the message undelivered (SMS); a message delivered first is never undelivered after
     * @return Timestamp|null
    */
    public function getUndeliveredAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('undeliveredAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'undeliveredAt'");
    }

    /**
     * Gets the undeliveredCode property value. The provider's error code of the undelivered report (Twilio's ErrorCode)
     * @return ContactExportOutboundMessage_undeliveredCode|null
    */
    public function getUndeliveredCode(): ?ContactExportOutboundMessage_undeliveredCode {
        $val = $this->getBackingStore()->get('undeliveredCode');
        if (is_null($val) || $val instanceof ContactExportOutboundMessage_undeliveredCode) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'undeliveredCode'");
    }

    /**
     * Gets the unsubscribedAt property value. When the contact first opted out by a link in the message, null when they did not
     * @return Timestamp|null
    */
    public function getUnsubscribedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('unsubscribedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unsubscribedAt'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('automationId', $this->getAutomationId());
        $writer->writeObjectValue('automationStepId', $this->getAutomationStepId());
        $writer->writeObjectValue('bouncedAt', $this->getBouncedAt());
        $writer->writeObjectValue('broadcastId', $this->getBroadcastId());
        $writer->writeBooleanValue('captured', $this->getCaptured());
        $writer->writeStringValue('channel', $this->getChannel());
        $writer->writeDateTimeValue('claimedAt', $this->getClaimedAt());
        $writer->writeObjectValue('clickedAt', $this->getClickedAt());
        $writer->writeObjectValue('complainedAt', $this->getComplainedAt());
        $writer->writeObjectValue('contentRefusedAt', $this->getContentRefusedAt());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeObjectValue('deliveredAt', $this->getDeliveredAt());
        $writer->writeStringValue('deliveryState', $this->getDeliveryState());
        $writer->writeStringValue('destination', $this->getDestination());
        $writer->writeObjectValue('destinations', $this->getDestinations());
        $writer->writeObjectValue('failure', $this->getFailure());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeStringValue('kind', $this->getKind());
        $writer->writeObjectValue('openedAt', $this->getOpenedAt());
        $writer->writeObjectValue('providerMessageId', $this->getProviderMessageId());
        $writer->writeObjectValue('sendingDomain', $this->getSendingDomain());
        $writer->writeObjectValue('sendingSource', $this->getSendingSource());
        $writer->writeObjectValue('sentAt', $this->getSentAt());
        $writer->writeEnumValue('skippedReason', $this->getSkippedReason());
        $writer->writeObjectValue('templateId', $this->getTemplateId());
        $writer->writeBooleanValue('tracked', $this->getTracked());
        $writer->writeObjectValue('trackingDecidedAt', $this->getTrackingDecidedAt());
        $writer->writeObjectValue('trackingWithdrawnAt', $this->getTrackingWithdrawnAt());
        $writer->writeObjectValue('undeliveredAt', $this->getUndeliveredAt());
        $writer->writeObjectValue('undeliveredCode', $this->getUndeliveredCode());
        $writer->writeObjectValue('unsubscribedAt', $this->getUnsubscribedAt());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the automationId property value. Automation that produced the message
     * @param EntityId|null $value Value to set for the automationId property.
    */
    public function setAutomationId(?EntityId $value): void {
        $this->getBackingStore()->set('automationId', $value);
    }

    /**
     * Sets the automationStepId property value. Id of the automation Step that produced the message, the same in every version
     * @param StepId|null $value Value to set for the automationStepId property.
    */
    public function setAutomationStepId(?StepId $value): void {
        $this->getBackingStore()->set('automationStepId', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the bouncedAt property value. When the provider first reported the message bounced
     * @param Timestamp|null $value Value to set for the bouncedAt property.
    */
    public function setBouncedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('bouncedAt', $value);
    }

    /**
     * Sets the broadcastId property value. Broadcast that produced the message
     * @param EntityId|null $value Value to set for the broadcastId property.
    */
    public function setBroadcastId(?EntityId $value): void {
        $this->getBackingStore()->set('broadcastId', $value);
    }

    /**
     * Sets the captured property value. True when the message went through a Test inbox: captured, not delivered
     * @param bool|null $value Value to set for the captured property.
    */
    public function setCaptured(?bool $value): void {
        $this->getBackingStore()->set('captured', $value);
    }

    /**
     * Sets the channel property value. Channel the message was sent over
     * @param string|null $value Value to set for the channel property.
    */
    public function setChannel(?string $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the claimedAt property value. When the send was claimed
     * @param DateTime|null $value Value to set for the claimedAt property.
    */
    public function setClaimedAt(?DateTime $value): void {
        $this->getBackingStore()->set('claimedAt', $value);
    }

    /**
     * Sets the clickedAt property value. When the contact first clicked a link of the message (a person, not a mail client)
     * @param Timestamp|null $value Value to set for the clickedAt property.
    */
    public function setClickedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('clickedAt', $value);
    }

    /**
     * Sets the complainedAt property value. When the provider first reported a spam complaint about the message
     * @param Timestamp|null $value Value to set for the complainedAt property.
    */
    public function setComplainedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('complainedAt', $value);
    }

    /**
     * Sets the contentRefusedAt property value. When the SMS provider refused the message for its content, at send time or in a final delivery report
     * @param Timestamp|null $value Value to set for the contentRefusedAt property.
    */
    public function setContentRefusedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('contentRefusedAt', $value);
    }

    /**
     * Sets the createdAt property value. Creation timestamp
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the deliveredAt property value. When the provider first reported the message delivered
     * @param Timestamp|null $value Value to set for the deliveredAt property.
    */
    public function setDeliveredAt(?Timestamp $value): void {
        $this->getBackingStore()->set('deliveredAt', $value);
    }

    /**
     * Sets the deliveryState property value. Where the message is in its delivery
     * @param string|null $value Value to set for the deliveryState property.
    */
    public function setDeliveryState(?string $value): void {
        $this->getBackingStore()->set('deliveryState', $value);
    }

    /**
     * Sets the destination property value. Address the message was sent to
     * @param string|null $value Value to set for the destination property.
    */
    public function setDestination(?string $value): void {
        $this->getBackingStore()->set('destination', $value);
    }

    /**
     * Sets the destinations property value. Every address a message rendered once for several went to (a Telegram message to thecontact's chats), `destination` among them; null for a message to one
     * @param ContactExportOutboundMessage_destinations|null $value Value to set for the destinations property.
    */
    public function setDestinations(?ContactExportOutboundMessage_destinations $value): void {
        $this->getBackingStore()->set('destinations', $value);
    }

    /**
     * Sets the failure property value. What a failed message failed with
     * @param ContactExportOutboundMessage_failure|null $value Value to set for the failure property.
    */
    public function setFailure(?ContactExportOutboundMessage_failure $value): void {
        $this->getBackingStore()->set('failure', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the kind property value. What kind of send produced the message
     * @param string|null $value Value to set for the kind property.
    */
    public function setKind(?string $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the openedAt property value. When the contact first opened the message (a person, not a mail client)
     * @param Timestamp|null $value Value to set for the openedAt property.
    */
    public function setOpenedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('openedAt', $value);
    }

    /**
     * Sets the providerMessageId property value. The provider's message id
     * @param ContactExportOutboundMessage_providerMessageId|null $value Value to set for the providerMessageId property.
    */
    public function setProviderMessageId(?ContactExportOutboundMessage_providerMessageId $value): void {
        $this->getBackingStore()->set('providerMessageId', $value);
    }

    /**
     * Sets the sendingDomain property value. Sending domain
     * @param ContactExportOutboundMessage_sendingDomain|null $value Value to set for the sendingDomain property.
    */
    public function setSendingDomain(?ContactExportOutboundMessage_sendingDomain $value): void {
        $this->getBackingStore()->set('sendingDomain', $value);
    }

    /**
     * Sets the sendingSource property value. The unsubscribe Sending source; null for a transactional or confirmation message
     * @param SendingSource|null $value Value to set for the sendingSource property.
    */
    public function setSendingSource(?SendingSource $value): void {
        $this->getBackingStore()->set('sendingSource', $value);
    }

    /**
     * Sets the sentAt property value. When the message was sent
     * @param Timestamp|null $value Value to set for the sentAt property.
    */
    public function setSentAt(?Timestamp $value): void {
        $this->getBackingStore()->set('sentAt', $value);
    }

    /**
     * Sets the skippedReason property value. Why a skipped message was skipped
     * @param SkippedReason|null $value Value to set for the skippedReason property.
    */
    public function setSkippedReason(?SkippedReason $value): void {
        $this->getBackingStore()->set('skippedReason', $value);
    }

    /**
     * Sets the templateId property value. Template the message was rendered from
     * @param EntityId|null $value Value to set for the templateId property.
    */
    public function setTemplateId(?EntityId $value): void {
        $this->getBackingStore()->set('templateId', $value);
    }

    /**
     * Sets the tracked property value. Whether the message went out tracked: with an open pixel and its links rewritten, or itslinks made Short tracked links (ADR 0120). False for a message no render decided (skippedbefore its render, or not rendered yet)
     * @param bool|null $value Value to set for the tracked property.
    */
    public function setTracked(?bool $value): void {
        $this->getBackingStore()->set('tracked', $value);
    }

    /**
     * Sets the trackingDecidedAt property value. When a render decided whether the message goes out tracked; null for a message no renderdecided, and for one sent before the moment was recorded, which went out tracked
     * @param Timestamp|null $value Value to set for the trackingDecidedAt property.
    */
    public function setTrackingDecidedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('trackingDecidedAt', $value);
    }

    /**
     * Sets the trackingWithdrawnAt property value. When the message's tracking was withdrawn (a refusal of the contact's, or the Workspace'sdefault turned to `dont_track`); null while it was not
     * @param Timestamp|null $value Value to set for the trackingWithdrawnAt property.
    */
    public function setTrackingWithdrawnAt(?Timestamp $value): void {
        $this->getBackingStore()->set('trackingWithdrawnAt', $value);
    }

    /**
     * Sets the undeliveredAt property value. When the provider reported the message undelivered (SMS); a message delivered first is never undelivered after
     * @param Timestamp|null $value Value to set for the undeliveredAt property.
    */
    public function setUndeliveredAt(?Timestamp $value): void {
        $this->getBackingStore()->set('undeliveredAt', $value);
    }

    /**
     * Sets the undeliveredCode property value. The provider's error code of the undelivered report (Twilio's ErrorCode)
     * @param ContactExportOutboundMessage_undeliveredCode|null $value Value to set for the undeliveredCode property.
    */
    public function setUndeliveredCode(?ContactExportOutboundMessage_undeliveredCode $value): void {
        $this->getBackingStore()->set('undeliveredCode', $value);
    }

    /**
     * Sets the unsubscribedAt property value. When the contact first opted out by a link in the message, null when they did not
     * @param Timestamp|null $value Value to set for the unsubscribedAt property.
    */
    public function setUnsubscribedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('unsubscribedAt', $value);
    }

}
