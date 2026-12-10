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
 * A DNS record to publish for a custom MAIL FROM, and the result of its last lookup
*/
class MailFromRecord implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new MailFromRecord and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return MailFromRecord
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): MailFromRecord {
        return new MailFromRecord();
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'found' => fn(ParseNode $n) => $o->setFound($n->getObjectValue([MailFromRecord_found::class, 'createFromDiscriminatorValue'])),
            'host' => fn(ParseNode $n) => $o->setHost($n->getStringValue()),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(MailFromRecord_type::class)),
            'value' => fn(ParseNode $n) => $o->setValue($n->getStringValue()),
        ];
    }

    /**
     * Gets the found property value. Whether DNS has this record; null when the lookup could not answer
     * @return MailFromRecord_found|null
    */
    public function getFound(): ?MailFromRecord_found {
        $val = $this->getBackingStore()->get('found');
        if (is_null($val) || $val instanceof MailFromRecord_found) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'found'");
    }

    /**
     * Gets the host property value. The custom MAIL FROM subdomain, configured or recommended
     * @return string|null
    */
    public function getHost(): ?string {
        $val = $this->getBackingStore()->get('host');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'host'");
    }

    /**
     * Gets the type property value. The MX or SPF TXT record
     * @return MailFromRecord_type|null
    */
    public function getType(): ?MailFromRecord_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof MailFromRecord_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Gets the value property value. The value to publish, including the priority for an MX record
     * @return string|null
    */
    public function getValue(): ?string {
        $val = $this->getBackingStore()->get('value');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'value'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('found', $this->getFound());
        $writer->writeStringValue('host', $this->getHost());
        $writer->writeEnumValue('type', $this->getType());
        $writer->writeStringValue('value', $this->getValue());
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
     * Sets the found property value. Whether DNS has this record; null when the lookup could not answer
     * @param MailFromRecord_found|null $value Value to set for the found property.
    */
    public function setFound(?MailFromRecord_found $value): void {
        $this->getBackingStore()->set('found', $value);
    }

    /**
     * Sets the host property value. The custom MAIL FROM subdomain, configured or recommended
     * @param string|null $value Value to set for the host property.
    */
    public function setHost(?string $value): void {
        $this->getBackingStore()->set('host', $value);
    }

    /**
     * Sets the type property value. The MX or SPF TXT record
     * @param MailFromRecord_type|null $value Value to set for the type property.
    */
    public function setType(?MailFromRecord_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

    /**
     * Sets the value property value. The value to publish, including the priority for an MX record
     * @param string|null $value Value to set for the value property.
    */
    public function setValue(?string $value): void {
        $this->getBackingStore()->set('value', $value);
    }

}
