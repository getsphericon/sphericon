<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * A Step that sends an email through the Integration it names
*/
class EmailStep implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EmailStep and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EmailStep
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EmailStep {
        return new EmailStep();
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
     * Gets the body property value. Email body as HTML, the server's render of `doc` in `style` with `previewText` as its preheader, empty while `doc` is null. Binds the Contact's fields plus `event.action` and `event.properties`: the Event the Enrollment began on (the one a Rule fired on, when a Rule enrolled), copied when it began; empty when no Event began it
     * @return string|null
    */
    public function getBody(): ?string {
        $val = $this->getBackingStore()->get('body');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'body'");
    }

    /**
     * Gets the doc property value. The message's document of Email blocks the body is rendered from (ADR 0218); null while nothing is written
     * @return array<EmailBlock>|null
    */
    public function getDoc(): ?array {
        $val = $this->getBackingStore()->get('doc');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, EmailBlock::class);
            /** @var array<EmailBlock>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'doc'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'body' => fn(ParseNode $n) => $o->setBody($n->getStringValue()),
            'doc' => fn(ParseNode $n) => $o->setDoc($n->getCollectionOfObjectValues([EmailBlock::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'integrationId' => fn(ParseNode $n) => $o->setIntegrationId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'previewText' => fn(ParseNode $n) => $o->setPreviewText($n->getStringValue()),
            'style' => fn(ParseNode $n) => $o->setStyle($n->getObjectValue([MessageStyle::class, 'createFromDiscriminatorValue'])),
            'subject' => fn(ParseNode $n) => $o->setSubject($n->getStringValue()),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(EmailStep_type::class)),
        ];
    }

    /**
     * Gets the id property value. The Step's id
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
     * Gets the integrationId property value. The Integration the Step sends through, of the email Channel; null is the Channel's default. Each send step names its own, so one automation may send through several (ADR 0081).
     * @return EntityId|null
    */
    public function getIntegrationId(): ?EntityId {
        $val = $this->getBackingStore()->get('integrationId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'integrationId'");
    }

    /**
     * Gets the previewText property value. The line an inbox shows after the subject; empty for none
     * @return string|null
    */
    public function getPreviewText(): ?string {
        $val = $this->getBackingStore()->get('previewText');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'previewText'");
    }

    /**
     * Gets the style property value. The message's style, copied from the Brand kit when the Step was written without one
     * @return MessageStyle|null
    */
    public function getStyle(): ?MessageStyle {
        $val = $this->getBackingStore()->get('style');
        if (is_null($val) || $val instanceof MessageStyle) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'style'");
    }

    /**
     * Gets the subject property value. Email subject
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
     * Gets the type property value. The type property
     * @return EmailStep_type|null
    */
    public function getType(): ?EmailStep_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof EmailStep_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('body', $this->getBody());
        $writer->writeCollectionOfObjectValues('doc', $this->getDoc());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeObjectValue('integrationId', $this->getIntegrationId());
        $writer->writeStringValue('previewText', $this->getPreviewText());
        $writer->writeObjectValue('style', $this->getStyle());
        $writer->writeStringValue('subject', $this->getSubject());
        $writer->writeEnumValue('type', $this->getType());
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
     * Sets the body property value. Email body as HTML, the server's render of `doc` in `style` with `previewText` as its preheader, empty while `doc` is null. Binds the Contact's fields plus `event.action` and `event.properties`: the Event the Enrollment began on (the one a Rule fired on, when a Rule enrolled), copied when it began; empty when no Event began it
     * @param string|null $value Value to set for the body property.
    */
    public function setBody(?string $value): void {
        $this->getBackingStore()->set('body', $value);
    }

    /**
     * Sets the doc property value. The message's document of Email blocks the body is rendered from (ADR 0218); null while nothing is written
     * @param array<EmailBlock>|null $value Value to set for the doc property.
    */
    public function setDoc(?array $value): void {
        $this->getBackingStore()->set('doc', $value);
    }

    /**
     * Sets the id property value. The Step's id
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the integrationId property value. The Integration the Step sends through, of the email Channel; null is the Channel's default. Each send step names its own, so one automation may send through several (ADR 0081).
     * @param EntityId|null $value Value to set for the integrationId property.
    */
    public function setIntegrationId(?EntityId $value): void {
        $this->getBackingStore()->set('integrationId', $value);
    }

    /**
     * Sets the previewText property value. The line an inbox shows after the subject; empty for none
     * @param string|null $value Value to set for the previewText property.
    */
    public function setPreviewText(?string $value): void {
        $this->getBackingStore()->set('previewText', $value);
    }

    /**
     * Sets the style property value. The message's style, copied from the Brand kit when the Step was written without one
     * @param MessageStyle|null $value Value to set for the style property.
    */
    public function setStyle(?MessageStyle $value): void {
        $this->getBackingStore()->set('style', $value);
    }

    /**
     * Sets the subject property value. Email subject
     * @param string|null $value Value to set for the subject property.
    */
    public function setSubject(?string $value): void {
        $this->getBackingStore()->set('subject', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param EmailStep_type|null $value Value to set for the type property.
    */
    public function setType(?EmailStep_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

}
