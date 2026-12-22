<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The data of `email.delayed`, `email.dropped`, `email.bounced` and `email.complained`
*/
class EmailDeliveryWebhookData implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EmailDeliveryWebhookData and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EmailDeliveryWebhookData
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EmailDeliveryWebhookData {
        return new EmailDeliveryWebhookData();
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
     * Gets the automationId property value. The automationId property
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
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the bounceKind property value. `hard`, `soft` or `sender`, on a bounce. `sender` is a Sender rejection: the receiving side refused the sender or the message, not the address, as its status code says (subject 7 or 6, `x.3.4`, `x.2.3`, `x.1.7`, `x.1.8`); it suppresses no one and counts in no Bounce rate. The address is fine: do not delete it
     * @return BounceKind|null
    */
    public function getBounceKind(): ?BounceKind {
        $val = $this->getBackingStore()->get('bounceKind');
        if (is_null($val) || $val instanceof BounceKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'bounceKind'");
    }

    /**
     * Gets the broadcastId property value. The broadcastId property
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
     * Gets the captured property value. Whether the email went to a sender that delivers nowhere outside (a Test inbox)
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
     * Gets the contactId property value. The Contact of the address; null when the address belongs to no Contact
     * @return EntityId|null
    */
    public function getContactId(): ?EntityId {
        $val = $this->getBackingStore()->get('contactId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contactId'");
    }

    /**
     * Gets the email property value. The address the email went to
     * @return string|null
    */
    public function getEmail(): ?string {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'email'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'automationId' => fn(ParseNode $n) => $o->setAutomationId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'bounceKind' => fn(ParseNode $n) => $o->setBounceKind($n->getEnumValue(BounceKind::class)),
            'broadcastId' => fn(ParseNode $n) => $o->setBroadcastId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'captured' => fn(ParseNode $n) => $o->setCaptured($n->getBooleanValue()),
            'contactId' => fn(ParseNode $n) => $o->setContactId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getStringValue()),
            'observedAt' => fn(ParseNode $n) => $o->setObservedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'outboundMessageId' => fn(ParseNode $n) => $o->setOutboundMessageId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'provider' => fn(ParseNode $n) => $o->setProvider($n->getObjectValue([EmailDeliveryWebhookData_provider::class, 'createFromDiscriminatorValue'])),
            'providerMessageId' => fn(ParseNode $n) => $o->setProviderMessageId($n->getObjectValue([EmailDeliveryWebhookData_providerMessageId::class, 'createFromDiscriminatorValue'])),
            'reason' => fn(ParseNode $n) => $o->setReason($n->getObjectValue([EmailDeliveryWebhookData_reason::class, 'createFromDiscriminatorValue'])),
            'sendingDomain' => fn(ParseNode $n) => $o->setSendingDomain($n->getObjectValue([EmailDeliveryWebhookData_sendingDomain::class, 'createFromDiscriminatorValue'])),
            'sendingSource' => fn(ParseNode $n) => $o->setSendingSource($n->getEnumValue(SendingSourceKind::class)),
            'statusCode' => fn(ParseNode $n) => $o->setStatusCode($n->getObjectValue([EmailDeliveryWebhookData_statusCode::class, 'createFromDiscriminatorValue'])),
            'surface' => fn(ParseNode $n) => $o->setSurface($n->getEnumValue(MessageSurface::class)),
        ];
    }

    /**
     * Gets the observedAt property value. When the provider observed it
     * @return Timestamp|null
    */
    public function getObservedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('observedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'observedAt'");
    }

    /**
     * Gets the outboundMessageId property value. The Message the report was linked to
     * @return EntityId|null
    */
    public function getOutboundMessageId(): ?EntityId {
        $val = $this->getBackingStore()->get('outboundMessageId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'outboundMessageId'");
    }

    /**
     * Gets the provider property value. The provider that reported it, its id in the provider catalog
     * @return EmailDeliveryWebhookData_provider|null
    */
    public function getProvider(): ?EmailDeliveryWebhookData_provider {
        $val = $this->getBackingStore()->get('provider');
        if (is_null($val) || $val instanceof EmailDeliveryWebhookData_provider) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'provider'");
    }

    /**
     * Gets the providerMessageId property value. The provider's id of the message
     * @return EmailDeliveryWebhookData_providerMessageId|null
    */
    public function getProviderMessageId(): ?EmailDeliveryWebhookData_providerMessageId {
        $val = $this->getBackingStore()->get('providerMessageId');
        if (is_null($val) || $val instanceof EmailDeliveryWebhookData_providerMessageId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'providerMessageId'");
    }

    /**
     * Gets the reason property value. The provider's short explanation of a bounce, delay or drop
     * @return EmailDeliveryWebhookData_reason|null
    */
    public function getReason(): ?EmailDeliveryWebhookData_reason {
        $val = $this->getBackingStore()->get('reason');
        if (is_null($val) || $val instanceof EmailDeliveryWebhookData_reason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'reason'");
    }

    /**
     * Gets the sendingDomain property value. The Sending domain the email was sent from
     * @return EmailDeliveryWebhookData_sendingDomain|null
    */
    public function getSendingDomain(): ?EmailDeliveryWebhookData_sendingDomain {
        $val = $this->getBackingStore()->get('sendingDomain');
        if (is_null($val) || $val instanceof EmailDeliveryWebhookData_sendingDomain) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingDomain'");
    }

    /**
     * Gets the sendingSource property value. The sendingSource property
     * @return SendingSourceKind|null
    */
    public function getSendingSource(): ?SendingSourceKind {
        $val = $this->getBackingStore()->get('sendingSource');
        if (is_null($val) || $val instanceof SendingSourceKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingSource'");
    }

    /**
     * Gets the statusCode property value. The RFC 3463 status code of a bounce
     * @return EmailDeliveryWebhookData_statusCode|null
    */
    public function getStatusCode(): ?EmailDeliveryWebhookData_statusCode {
        $val = $this->getBackingStore()->get('statusCode');
        if (is_null($val) || $val instanceof EmailDeliveryWebhookData_statusCode) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'statusCode'");
    }

    /**
     * Gets the surface property value. The surface that sent the email
     * @return MessageSurface|null
    */
    public function getSurface(): ?MessageSurface {
        $val = $this->getBackingStore()->get('surface');
        if (is_null($val) || $val instanceof MessageSurface) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'surface'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('automationId', $this->getAutomationId());
        $writer->writeEnumValue('bounceKind', $this->getBounceKind());
        $writer->writeObjectValue('broadcastId', $this->getBroadcastId());
        $writer->writeBooleanValue('captured', $this->getCaptured());
        $writer->writeObjectValue('contactId', $this->getContactId());
        $writer->writeStringValue('email', $this->getEmail());
        $writer->writeObjectValue('observedAt', $this->getObservedAt());
        $writer->writeObjectValue('outboundMessageId', $this->getOutboundMessageId());
        $writer->writeObjectValue('provider', $this->getProvider());
        $writer->writeObjectValue('providerMessageId', $this->getProviderMessageId());
        $writer->writeObjectValue('reason', $this->getReason());
        $writer->writeObjectValue('sendingDomain', $this->getSendingDomain());
        $writer->writeEnumValue('sendingSource', $this->getSendingSource());
        $writer->writeObjectValue('statusCode', $this->getStatusCode());
        $writer->writeEnumValue('surface', $this->getSurface());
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
     * Sets the automationId property value. The automationId property
     * @param EntityId|null $value Value to set for the automationId property.
    */
    public function setAutomationId(?EntityId $value): void {
        $this->getBackingStore()->set('automationId', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the bounceKind property value. `hard`, `soft` or `sender`, on a bounce. `sender` is a Sender rejection: the receiving side refused the sender or the message, not the address, as its status code says (subject 7 or 6, `x.3.4`, `x.2.3`, `x.1.7`, `x.1.8`); it suppresses no one and counts in no Bounce rate. The address is fine: do not delete it
     * @param BounceKind|null $value Value to set for the bounceKind property.
    */
    public function setBounceKind(?BounceKind $value): void {
        $this->getBackingStore()->set('bounceKind', $value);
    }

    /**
     * Sets the broadcastId property value. The broadcastId property
     * @param EntityId|null $value Value to set for the broadcastId property.
    */
    public function setBroadcastId(?EntityId $value): void {
        $this->getBackingStore()->set('broadcastId', $value);
    }

    /**
     * Sets the captured property value. Whether the email went to a sender that delivers nowhere outside (a Test inbox)
     * @param bool|null $value Value to set for the captured property.
    */
    public function setCaptured(?bool $value): void {
        $this->getBackingStore()->set('captured', $value);
    }

    /**
     * Sets the contactId property value. The Contact of the address; null when the address belongs to no Contact
     * @param EntityId|null $value Value to set for the contactId property.
    */
    public function setContactId(?EntityId $value): void {
        $this->getBackingStore()->set('contactId', $value);
    }

    /**
     * Sets the email property value. The address the email went to
     * @param string|null $value Value to set for the email property.
    */
    public function setEmail(?string $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the observedAt property value. When the provider observed it
     * @param Timestamp|null $value Value to set for the observedAt property.
    */
    public function setObservedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('observedAt', $value);
    }

    /**
     * Sets the outboundMessageId property value. The Message the report was linked to
     * @param EntityId|null $value Value to set for the outboundMessageId property.
    */
    public function setOutboundMessageId(?EntityId $value): void {
        $this->getBackingStore()->set('outboundMessageId', $value);
    }

    /**
     * Sets the provider property value. The provider that reported it, its id in the provider catalog
     * @param EmailDeliveryWebhookData_provider|null $value Value to set for the provider property.
    */
    public function setProvider(?EmailDeliveryWebhookData_provider $value): void {
        $this->getBackingStore()->set('provider', $value);
    }

    /**
     * Sets the providerMessageId property value. The provider's id of the message
     * @param EmailDeliveryWebhookData_providerMessageId|null $value Value to set for the providerMessageId property.
    */
    public function setProviderMessageId(?EmailDeliveryWebhookData_providerMessageId $value): void {
        $this->getBackingStore()->set('providerMessageId', $value);
    }

    /**
     * Sets the reason property value. The provider's short explanation of a bounce, delay or drop
     * @param EmailDeliveryWebhookData_reason|null $value Value to set for the reason property.
    */
    public function setReason(?EmailDeliveryWebhookData_reason $value): void {
        $this->getBackingStore()->set('reason', $value);
    }

    /**
     * Sets the sendingDomain property value. The Sending domain the email was sent from
     * @param EmailDeliveryWebhookData_sendingDomain|null $value Value to set for the sendingDomain property.
    */
    public function setSendingDomain(?EmailDeliveryWebhookData_sendingDomain $value): void {
        $this->getBackingStore()->set('sendingDomain', $value);
    }

    /**
     * Sets the sendingSource property value. The sendingSource property
     * @param SendingSourceKind|null $value Value to set for the sendingSource property.
    */
    public function setSendingSource(?SendingSourceKind $value): void {
        $this->getBackingStore()->set('sendingSource', $value);
    }

    /**
     * Sets the statusCode property value. The RFC 3463 status code of a bounce
     * @param EmailDeliveryWebhookData_statusCode|null $value Value to set for the statusCode property.
    */
    public function setStatusCode(?EmailDeliveryWebhookData_statusCode $value): void {
        $this->getBackingStore()->set('statusCode', $value);
    }

    /**
     * Sets the surface property value. The surface that sent the email
     * @param MessageSurface|null $value Value to set for the surface property.
    */
    public function setSurface(?MessageSurface $value): void {
        $this->getBackingStore()->set('surface', $value);
    }

}
