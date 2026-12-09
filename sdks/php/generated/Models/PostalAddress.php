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
 * A Workspace’s physical mailing address in the layout of its country (ADR 0183).
*/
class PostalAddress implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new PostalAddress and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return PostalAddress
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): PostalAddress {
        return new PostalAddress();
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
     * Gets the country property value. ISO 3166-1 alpha-2 country code
     * @return string|null
    */
    public function getCountry(): ?string {
        $val = $this->getBackingStore()->get('country');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'country'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'country' => fn(ParseNode $n) => $o->setCountry($n->getStringValue()),
            'line1' => fn(ParseNode $n) => $o->setLine1($n->getStringValue()),
            'line2' => fn(ParseNode $n) => $o->setLine2($n->getStringValue()),
            'line3' => fn(ParseNode $n) => $o->setLine3($n->getStringValue()),
            'locality' => fn(ParseNode $n) => $o->setLocality($n->getStringValue()),
            'postalCode' => fn(ParseNode $n) => $o->setPostalCode($n->getStringValue()),
            'region' => fn(ParseNode $n) => $o->setRegion($n->getStringValue()),
            'sublocality' => fn(ParseNode $n) => $o->setSublocality($n->getStringValue()),
        ];
    }

    /**
     * Gets the line1 property value. First address line
     * @return string|null
    */
    public function getLine1(): ?string {
        $val = $this->getBackingStore()->get('line1');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'line1'");
    }

    /**
     * Gets the line2 property value. Second address line
     * @return string|null
    */
    public function getLine2(): ?string {
        $val = $this->getBackingStore()->get('line2');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'line2'");
    }

    /**
     * Gets the line3 property value. Third address line
     * @return string|null
    */
    public function getLine3(): ?string {
        $val = $this->getBackingStore()->get('line3');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'line3'");
    }

    /**
     * Gets the locality property value. City or town
     * @return string|null
    */
    public function getLocality(): ?string {
        $val = $this->getBackingStore()->get('locality');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'locality'");
    }

    /**
     * Gets the postalCode property value. Postal code
     * @return string|null
    */
    public function getPostalCode(): ?string {
        $val = $this->getBackingStore()->get('postalCode');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'postalCode'");
    }

    /**
     * Gets the region property value. Region code where the country lists regions, otherwise its name
     * @return string|null
    */
    public function getRegion(): ?string {
        $val = $this->getBackingStore()->get('region');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'region'");
    }

    /**
     * Gets the sublocality property value. District or neighborhood
     * @return string|null
    */
    public function getSublocality(): ?string {
        $val = $this->getBackingStore()->get('sublocality');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sublocality'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('country', $this->getCountry());
        $writer->writeStringValue('line1', $this->getLine1());
        $writer->writeStringValue('line2', $this->getLine2());
        $writer->writeStringValue('line3', $this->getLine3());
        $writer->writeStringValue('locality', $this->getLocality());
        $writer->writeStringValue('postalCode', $this->getPostalCode());
        $writer->writeStringValue('region', $this->getRegion());
        $writer->writeStringValue('sublocality', $this->getSublocality());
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
     * Sets the country property value. ISO 3166-1 alpha-2 country code
     * @param string|null $value Value to set for the country property.
    */
    public function setCountry(?string $value): void {
        $this->getBackingStore()->set('country', $value);
    }

    /**
     * Sets the line1 property value. First address line
     * @param string|null $value Value to set for the line1 property.
    */
    public function setLine1(?string $value): void {
        $this->getBackingStore()->set('line1', $value);
    }

    /**
     * Sets the line2 property value. Second address line
     * @param string|null $value Value to set for the line2 property.
    */
    public function setLine2(?string $value): void {
        $this->getBackingStore()->set('line2', $value);
    }

    /**
     * Sets the line3 property value. Third address line
     * @param string|null $value Value to set for the line3 property.
    */
    public function setLine3(?string $value): void {
        $this->getBackingStore()->set('line3', $value);
    }

    /**
     * Sets the locality property value. City or town
     * @param string|null $value Value to set for the locality property.
    */
    public function setLocality(?string $value): void {
        $this->getBackingStore()->set('locality', $value);
    }

    /**
     * Sets the postalCode property value. Postal code
     * @param string|null $value Value to set for the postalCode property.
    */
    public function setPostalCode(?string $value): void {
        $this->getBackingStore()->set('postalCode', $value);
    }

    /**
     * Sets the region property value. Region code where the country lists regions, otherwise its name
     * @param string|null $value Value to set for the region property.
    */
    public function setRegion(?string $value): void {
        $this->getBackingStore()->set('region', $value);
    }

    /**
     * Sets the sublocality property value. District or neighborhood
     * @param string|null $value Value to set for the sublocality property.
    */
    public function setSublocality(?string $value): void {
        $this->getBackingStore()->set('sublocality', $value);
    }

}
