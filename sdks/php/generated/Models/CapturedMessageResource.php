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
 * A message a Test inbox kept instead of sending it out: what the recipient would have received
*/
class CapturedMessageResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CapturedMessageResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CapturedMessageResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CapturedMessageResource {
        return new CapturedMessageResource();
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
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the createdAt property value. When the message was captured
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'fromName' => fn(ParseNode $n) => $o->setFromName($n->getObjectValue([CapturedMessageResource_fromName::class, 'createFromDiscriminatorValue'])),
            'fromUnverified' => fn(ParseNode $n) => $o->setFromUnverified($n->getBooleanValue()),
            'headers' => fn(ParseNode $n) => $o->setHeaders($n->getCollectionOfObjectValues([CapturedMessageHeader::class, 'createFromDiscriminatorValue'])),
            'html' => fn(ParseNode $n) => $o->setHtml($n->getStringValue()),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'integrationId' => fn(ParseNode $n) => $o->setIntegrationId($n->getStringValue()),
            'links' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setLinks($val);
            },
            'outboundMessageId' => fn(ParseNode $n) => $o->setOutboundMessageId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'recipient' => fn(ParseNode $n) => $o->setRecipient($n->getStringValue()),
            'sendingSource' => fn(ParseNode $n) => $o->setSendingSource($n->getObjectValue([SendingSource::class, 'createFromDiscriminatorValue'])),
            'subject' => fn(ParseNode $n) => $o->setSubject($n->getStringValue()),
            'surface' => fn(ParseNode $n) => $o->setSurface($n->getEnumValue(CapturedMessageSurface::class)),
            'text' => fn(ParseNode $n) => $o->setText($n->getStringValue()),
        ];
    }

    /**
     * Gets the from property value. The From address as it was, not rewritten
     * @return string|null
    */
    public function getFrom(): ?string {
        $val = $this->getBackingStore()->get('from');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'from'");
    }

    /**
     * Gets the fromName property value. The From name; null when the message has none
     * @return CapturedMessageResource_fromName|null
    */
    public function getFromName(): ?CapturedMessageResource_fromName {
        $val = $this->getBackingStore()->get('fromName');
        if (is_null($val) || $val instanceof CapturedMessageResource_fromName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fromName'");
    }

    /**
     * Gets the fromUnverified property value. True when the From is not on a verified Sending domain: the message would not pass the Sending-domain gate at a provider that delivers outside
     * @return bool|null
    */
    public function getFromUnverified(): ?bool {
        $val = $this->getBackingStore()->get('fromUnverified');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fromUnverified'");
    }

    /**
     * Gets the headers property value. The header lines the message would carry on the wire, in order
     * @return array<CapturedMessageHeader>|null
    */
    public function getHeaders(): ?array {
        $val = $this->getBackingStore()->get('headers');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, CapturedMessageHeader::class);
            /** @var array<CapturedMessageHeader>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'headers'");
    }

    /**
     * Gets the html property value. The HTML part
     * @return string|null
    */
    public function getHtml(): ?string {
        $val = $this->getBackingStore()->get('html');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'html'");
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
     * Gets the integrationId property value. The Test inbox (Integration) that captured the message
     * @return string|null
    */
    public function getIntegrationId(): ?string {
        $val = $this->getBackingStore()->get('integrationId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'integrationId'");
    }

    /**
     * Gets the links property value. The URLs of the links of the HTML part, tracker links as the recipient would get them
     * @return array<string>|null
    */
    public function getLinks(): ?array {
        $val = $this->getBackingStore()->get('links');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'links'");
    }

    /**
     * Gets the outboundMessageId property value. The Outbound message of the send; null for a Test send, which records none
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
     * Gets the recipient property value. Normalized (lower-cased) recipient address
     * @return string|null
    */
    public function getRecipient(): ?string {
        $val = $this->getBackingStore()->get('recipient');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'recipient'");
    }

    /**
     * Gets the sendingSource property value. The Sending source of a Broadcast or Automation send; null for a Transactional or Test send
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
     * Gets the subject property value. The subject
     * @return string|null
    */
    public function getSubject(): ?string {
        $val = $this->getBackingStore()->get('subject');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'subject'");
    }

    /**
     * Gets the surface property value. The surface that asked for the send
     * @return CapturedMessageSurface|null
    */
    public function getSurface(): ?CapturedMessageSurface {
        $val = $this->getBackingStore()->get('surface');
        if (is_null($val) || $val instanceof CapturedMessageSurface) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'surface'");
    }

    /**
     * Gets the text property value. The text part
     * @return string|null
    */
    public function getText(): ?string {
        $val = $this->getBackingStore()->get('text');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'text'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeStringValue('from', $this->getFrom());
        $writer->writeObjectValue('fromName', $this->getFromName());
        $writer->writeBooleanValue('fromUnverified', $this->getFromUnverified());
        $writer->writeCollectionOfObjectValues('headers', $this->getHeaders());
        $writer->writeStringValue('html', $this->getHtml());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeStringValue('integrationId', $this->getIntegrationId());
        $writer->writeCollectionOfPrimitiveValues('links', $this->getLinks());
        $writer->writeObjectValue('outboundMessageId', $this->getOutboundMessageId());
        $writer->writeStringValue('recipient', $this->getRecipient());
        $writer->writeObjectValue('sendingSource', $this->getSendingSource());
        $writer->writeStringValue('subject', $this->getSubject());
        $writer->writeEnumValue('surface', $this->getSurface());
        $writer->writeStringValue('text', $this->getText());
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
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the createdAt property value. When the message was captured
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the from property value. The From address as it was, not rewritten
     * @param string|null $value Value to set for the from property.
    */
    public function setFrom(?string $value): void {
        $this->getBackingStore()->set('from', $value);
    }

    /**
     * Sets the fromName property value. The From name; null when the message has none
     * @param CapturedMessageResource_fromName|null $value Value to set for the fromName property.
    */
    public function setFromName(?CapturedMessageResource_fromName $value): void {
        $this->getBackingStore()->set('fromName', $value);
    }

    /**
     * Sets the fromUnverified property value. True when the From is not on a verified Sending domain: the message would not pass the Sending-domain gate at a provider that delivers outside
     * @param bool|null $value Value to set for the fromUnverified property.
    */
    public function setFromUnverified(?bool $value): void {
        $this->getBackingStore()->set('fromUnverified', $value);
    }

    /**
     * Sets the headers property value. The header lines the message would carry on the wire, in order
     * @param array<CapturedMessageHeader>|null $value Value to set for the headers property.
    */
    public function setHeaders(?array $value): void {
        $this->getBackingStore()->set('headers', $value);
    }

    /**
     * Sets the html property value. The HTML part
     * @param string|null $value Value to set for the html property.
    */
    public function setHtml(?string $value): void {
        $this->getBackingStore()->set('html', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the integrationId property value. The Test inbox (Integration) that captured the message
     * @param string|null $value Value to set for the integrationId property.
    */
    public function setIntegrationId(?string $value): void {
        $this->getBackingStore()->set('integrationId', $value);
    }

    /**
     * Sets the links property value. The URLs of the links of the HTML part, tracker links as the recipient would get them
     * @param array<string>|null $value Value to set for the links property.
    */
    public function setLinks(?array $value): void {
        $this->getBackingStore()->set('links', $value);
    }

    /**
     * Sets the outboundMessageId property value. The Outbound message of the send; null for a Test send, which records none
     * @param EntityId|null $value Value to set for the outboundMessageId property.
    */
    public function setOutboundMessageId(?EntityId $value): void {
        $this->getBackingStore()->set('outboundMessageId', $value);
    }

    /**
     * Sets the recipient property value. Normalized (lower-cased) recipient address
     * @param string|null $value Value to set for the recipient property.
    */
    public function setRecipient(?string $value): void {
        $this->getBackingStore()->set('recipient', $value);
    }

    /**
     * Sets the sendingSource property value. The Sending source of a Broadcast or Automation send; null for a Transactional or Test send
     * @param SendingSource|null $value Value to set for the sendingSource property.
    */
    public function setSendingSource(?SendingSource $value): void {
        $this->getBackingStore()->set('sendingSource', $value);
    }

    /**
     * Sets the subject property value. The subject
     * @param string|null $value Value to set for the subject property.
    */
    public function setSubject(?string $value): void {
        $this->getBackingStore()->set('subject', $value);
    }

    /**
     * Sets the surface property value. The surface that asked for the send
     * @param CapturedMessageSurface|null $value Value to set for the surface property.
    */
    public function setSurface(?CapturedMessageSurface $value): void {
        $this->getBackingStore()->set('surface', $value);
    }

    /**
     * Sets the text property value. The text part
     * @param string|null $value Value to set for the text property.
    */
    public function setText(?string $value): void {
        $this->getBackingStore()->set('text', $value);
    }

}
