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
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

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
     * @return string|null
    */
    public function getAutomationId(): ?string {
        $val = $this->getBackingStore()->get('automationId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationId'");
    }

    /**
     * Gets the automationStepId property value. Id of the automation Step that produced the message, the same in every version
     * @return string|null
    */
    public function getAutomationStepId(): ?string {
        $val = $this->getBackingStore()->get('automationStepId');
        if (is_null($val) || is_string($val)) {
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
     * @return string|null
    */
    public function getBouncedAt(): ?string {
        $val = $this->getBackingStore()->get('bouncedAt');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'bouncedAt'");
    }

    /**
     * Gets the broadcastId property value. Broadcast that produced the message
     * @return string|null
    */
    public function getBroadcastId(): ?string {
        $val = $this->getBackingStore()->get('broadcastId');
        if (is_null($val) || is_string($val)) {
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
     * @return string|null
    */
    public function getClickedAt(): ?string {
        $val = $this->getBackingStore()->get('clickedAt');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clickedAt'");
    }

    /**
     * Gets the complainedAt property value. When the provider first reported a spam complaint about the message
     * @return string|null
    */
    public function getComplainedAt(): ?string {
        $val = $this->getBackingStore()->get('complainedAt');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'complainedAt'");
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
     * @return string|null
    */
    public function getDeliveredAt(): ?string {
        $val = $this->getBackingStore()->get('deliveredAt');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'deliveredAt'");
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
     * @return array<string>|null
    */
    public function getDestinations(): ?array {
        $val = $this->getBackingStore()->get('destinations');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'destinations'");
    }

    /**
     * Gets the failure property value. What a failed message failed with
     * @return string|null
    */
    public function getFailure(): ?string {
        $val = $this->getBackingStore()->get('failure');
        if (is_null($val) || is_string($val)) {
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
            'automationId' => fn(ParseNode $n) => $o->setAutomationId($n->getStringValue()),
            'automationStepId' => fn(ParseNode $n) => $o->setAutomationStepId($n->getStringValue()),
            'bouncedAt' => fn(ParseNode $n) => $o->setBouncedAt($n->getStringValue()),
            'broadcastId' => fn(ParseNode $n) => $o->setBroadcastId($n->getStringValue()),
            'captured' => fn(ParseNode $n) => $o->setCaptured($n->getBooleanValue()),
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getStringValue()),
            'claimedAt' => fn(ParseNode $n) => $o->setClaimedAt($n->getDateTimeValue()),
            'clickedAt' => fn(ParseNode $n) => $o->setClickedAt($n->getStringValue()),
            'complainedAt' => fn(ParseNode $n) => $o->setComplainedAt($n->getStringValue()),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'deliveredAt' => fn(ParseNode $n) => $o->setDeliveredAt($n->getStringValue()),
            'destination' => fn(ParseNode $n) => $o->setDestination($n->getStringValue()),
            'destinations' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setDestinations($val);
            },
            'failure' => fn(ParseNode $n) => $o->setFailure($n->getStringValue()),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getStringValue()),
            'openedAt' => fn(ParseNode $n) => $o->setOpenedAt($n->getStringValue()),
            'providerMessageId' => fn(ParseNode $n) => $o->setProviderMessageId($n->getStringValue()),
            'sendingDomain' => fn(ParseNode $n) => $o->setSendingDomain($n->getStringValue()),
            'sendingSource' => fn(ParseNode $n) => $o->setSendingSource($n->getObjectValue([ContactExportOutboundMessage_sendingSource::class, 'createFromDiscriminatorValue'])),
            'sentAt' => fn(ParseNode $n) => $o->setSentAt($n->getStringValue()),
            'skippedReason' => fn(ParseNode $n) => $o->setSkippedReason($n->getEnumValue(SkippedReason::class)),
            'status' => fn(ParseNode $n) => $o->setStatus($n->getStringValue()),
            'templateId' => fn(ParseNode $n) => $o->setTemplateId($n->getStringValue()),
            'tracked' => fn(ParseNode $n) => $o->setTracked($n->getBooleanValue()),
            'trackingDecidedAt' => fn(ParseNode $n) => $o->setTrackingDecidedAt($n->getStringValue()),
            'trackingWithdrawnAt' => fn(ParseNode $n) => $o->setTrackingWithdrawnAt($n->getStringValue()),
            'undeliveredAt' => fn(ParseNode $n) => $o->setUndeliveredAt($n->getStringValue()),
            'undeliveredCode' => fn(ParseNode $n) => $o->setUndeliveredCode($n->getStringValue()),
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
     * @return string|null
    */
    public function getOpenedAt(): ?string {
        $val = $this->getBackingStore()->get('openedAt');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'openedAt'");
    }

    /**
     * Gets the providerMessageId property value. The provider's message id
     * @return string|null
    */
    public function getProviderMessageId(): ?string {
        $val = $this->getBackingStore()->get('providerMessageId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'providerMessageId'");
    }

    /**
     * Gets the sendingDomain property value. Sending domain
     * @return string|null
    */
    public function getSendingDomain(): ?string {
        $val = $this->getBackingStore()->get('sendingDomain');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingDomain'");
    }

    /**
     * Gets the sendingSource property value. The unsubscribe Sending source; null for a transactional or confirmation message
     * @return ContactExportOutboundMessage_sendingSource|null
    */
    public function getSendingSource(): ?ContactExportOutboundMessage_sendingSource {
        $val = $this->getBackingStore()->get('sendingSource');
        if (is_null($val) || $val instanceof ContactExportOutboundMessage_sendingSource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingSource'");
    }

    /**
     * Gets the sentAt property value. When the message was sent
     * @return string|null
    */
    public function getSentAt(): ?string {
        $val = $this->getBackingStore()->get('sentAt');
        if (is_null($val) || is_string($val)) {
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
     * Gets the status property value. Delivery status
     * @return string|null
    */
    public function getStatus(): ?string {
        $val = $this->getBackingStore()->get('status');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'status'");
    }

    /**
     * Gets the templateId property value. Template the message was rendered from
     * @return string|null
    */
    public function getTemplateId(): ?string {
        $val = $this->getBackingStore()->get('templateId');
        if (is_null($val) || is_string($val)) {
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
     * @return string|null
    */
    public function getTrackingDecidedAt(): ?string {
        $val = $this->getBackingStore()->get('trackingDecidedAt');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'trackingDecidedAt'");
    }

    /**
     * Gets the trackingWithdrawnAt property value. When the message's tracking was withdrawn (a refusal of the contact's, or the Workspace'sdefault turned to `dont_track`); null while it was not
     * @return string|null
    */
    public function getTrackingWithdrawnAt(): ?string {
        $val = $this->getBackingStore()->get('trackingWithdrawnAt');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'trackingWithdrawnAt'");
    }

    /**
     * Gets the undeliveredAt property value. When the provider reported the message undelivered (SMS); a message delivered first is never undelivered after
     * @return string|null
    */
    public function getUndeliveredAt(): ?string {
        $val = $this->getBackingStore()->get('undeliveredAt');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'undeliveredAt'");
    }

    /**
     * Gets the undeliveredCode property value. The provider's error code of the undelivered report (Twilio's ErrorCode)
     * @return string|null
    */
    public function getUndeliveredCode(): ?string {
        $val = $this->getBackingStore()->get('undeliveredCode');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'undeliveredCode'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('automationId', $this->getAutomationId());
        $writer->writeStringValue('automationStepId', $this->getAutomationStepId());
        $writer->writeStringValue('bouncedAt', $this->getBouncedAt());
        $writer->writeStringValue('broadcastId', $this->getBroadcastId());
        $writer->writeBooleanValue('captured', $this->getCaptured());
        $writer->writeStringValue('channel', $this->getChannel());
        $writer->writeDateTimeValue('claimedAt', $this->getClaimedAt());
        $writer->writeStringValue('clickedAt', $this->getClickedAt());
        $writer->writeStringValue('complainedAt', $this->getComplainedAt());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeStringValue('deliveredAt', $this->getDeliveredAt());
        $writer->writeStringValue('destination', $this->getDestination());
        $writer->writeCollectionOfPrimitiveValues('destinations', $this->getDestinations());
        $writer->writeStringValue('failure', $this->getFailure());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeStringValue('kind', $this->getKind());
        $writer->writeStringValue('openedAt', $this->getOpenedAt());
        $writer->writeStringValue('providerMessageId', $this->getProviderMessageId());
        $writer->writeStringValue('sendingDomain', $this->getSendingDomain());
        $writer->writeObjectValue('sendingSource', $this->getSendingSource());
        $writer->writeStringValue('sentAt', $this->getSentAt());
        $writer->writeEnumValue('skippedReason', $this->getSkippedReason());
        $writer->writeStringValue('status', $this->getStatus());
        $writer->writeStringValue('templateId', $this->getTemplateId());
        $writer->writeBooleanValue('tracked', $this->getTracked());
        $writer->writeStringValue('trackingDecidedAt', $this->getTrackingDecidedAt());
        $writer->writeStringValue('trackingWithdrawnAt', $this->getTrackingWithdrawnAt());
        $writer->writeStringValue('undeliveredAt', $this->getUndeliveredAt());
        $writer->writeStringValue('undeliveredCode', $this->getUndeliveredCode());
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
     * @param string|null $value Value to set for the automationId property.
    */
    public function setAutomationId(?string $value): void {
        $this->getBackingStore()->set('automationId', $value);
    }

    /**
     * Sets the automationStepId property value. Id of the automation Step that produced the message, the same in every version
     * @param string|null $value Value to set for the automationStepId property.
    */
    public function setAutomationStepId(?string $value): void {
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
     * @param string|null $value Value to set for the bouncedAt property.
    */
    public function setBouncedAt(?string $value): void {
        $this->getBackingStore()->set('bouncedAt', $value);
    }

    /**
     * Sets the broadcastId property value. Broadcast that produced the message
     * @param string|null $value Value to set for the broadcastId property.
    */
    public function setBroadcastId(?string $value): void {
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
     * @param string|null $value Value to set for the clickedAt property.
    */
    public function setClickedAt(?string $value): void {
        $this->getBackingStore()->set('clickedAt', $value);
    }

    /**
     * Sets the complainedAt property value. When the provider first reported a spam complaint about the message
     * @param string|null $value Value to set for the complainedAt property.
    */
    public function setComplainedAt(?string $value): void {
        $this->getBackingStore()->set('complainedAt', $value);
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
     * @param string|null $value Value to set for the deliveredAt property.
    */
    public function setDeliveredAt(?string $value): void {
        $this->getBackingStore()->set('deliveredAt', $value);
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
     * @param array<string>|null $value Value to set for the destinations property.
    */
    public function setDestinations(?array $value): void {
        $this->getBackingStore()->set('destinations', $value);
    }

    /**
     * Sets the failure property value. What a failed message failed with
     * @param string|null $value Value to set for the failure property.
    */
    public function setFailure(?string $value): void {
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
     * @param string|null $value Value to set for the openedAt property.
    */
    public function setOpenedAt(?string $value): void {
        $this->getBackingStore()->set('openedAt', $value);
    }

    /**
     * Sets the providerMessageId property value. The provider's message id
     * @param string|null $value Value to set for the providerMessageId property.
    */
    public function setProviderMessageId(?string $value): void {
        $this->getBackingStore()->set('providerMessageId', $value);
    }

    /**
     * Sets the sendingDomain property value. Sending domain
     * @param string|null $value Value to set for the sendingDomain property.
    */
    public function setSendingDomain(?string $value): void {
        $this->getBackingStore()->set('sendingDomain', $value);
    }

    /**
     * Sets the sendingSource property value. The unsubscribe Sending source; null for a transactional or confirmation message
     * @param ContactExportOutboundMessage_sendingSource|null $value Value to set for the sendingSource property.
    */
    public function setSendingSource(?ContactExportOutboundMessage_sendingSource $value): void {
        $this->getBackingStore()->set('sendingSource', $value);
    }

    /**
     * Sets the sentAt property value. When the message was sent
     * @param string|null $value Value to set for the sentAt property.
    */
    public function setSentAt(?string $value): void {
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
     * Sets the status property value. Delivery status
     * @param string|null $value Value to set for the status property.
    */
    public function setStatus(?string $value): void {
        $this->getBackingStore()->set('status', $value);
    }

    /**
     * Sets the templateId property value. Template the message was rendered from
     * @param string|null $value Value to set for the templateId property.
    */
    public function setTemplateId(?string $value): void {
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
     * @param string|null $value Value to set for the trackingDecidedAt property.
    */
    public function setTrackingDecidedAt(?string $value): void {
        $this->getBackingStore()->set('trackingDecidedAt', $value);
    }

    /**
     * Sets the trackingWithdrawnAt property value. When the message's tracking was withdrawn (a refusal of the contact's, or the Workspace'sdefault turned to `dont_track`); null while it was not
     * @param string|null $value Value to set for the trackingWithdrawnAt property.
    */
    public function setTrackingWithdrawnAt(?string $value): void {
        $this->getBackingStore()->set('trackingWithdrawnAt', $value);
    }

    /**
     * Sets the undeliveredAt property value. When the provider reported the message undelivered (SMS); a message delivered first is never undelivered after
     * @param string|null $value Value to set for the undeliveredAt property.
    */
    public function setUndeliveredAt(?string $value): void {
        $this->getBackingStore()->set('undeliveredAt', $value);
    }

    /**
     * Sets the undeliveredCode property value. The provider's error code of the undelivered report (Twilio's ErrorCode)
     * @param string|null $value Value to set for the undeliveredCode property.
    */
    public function setUndeliveredCode(?string $value): void {
        $this->getBackingStore()->set('undeliveredCode', $value);
    }

}
