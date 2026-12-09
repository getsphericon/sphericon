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
 * Wait until the next moment a local time comes, on chosen weekdays or on any day, in theContact's time zone, or the Workspace time zone when the Contact has no valid one (ADR 0126)
*/
class WaitUntilTimeOfDay implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WaitUntilTimeOfDay and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WaitUntilTimeOfDay
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WaitUntilTimeOfDay {
        return new WaitUntilTimeOfDay();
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
            'form' => fn(ParseNode $n) => $o->setForm($n->getEnumValue(WaitUntilTimeOfDay_form::class)),
            'localTime' => fn(ParseNode $n) => $o->setLocalTime($n->getStringValue()),
            'weekdays' => fn(ParseNode $n) => $o->setWeekdays($n->getCollectionOfEnumValues(Weekday::class)),
        ];
    }

    /**
     * Gets the form property value. The form property
     * @return WaitUntilTimeOfDay_form|null
    */
    public function getForm(): ?WaitUntilTimeOfDay_form {
        $val = $this->getBackingStore()->get('form');
        if (is_null($val) || $val instanceof WaitUntilTimeOfDay_form) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'form'");
    }

    /**
     * Gets the localTime property value. The local time of day
     * @return string|null
    */
    public function getLocalTime(): ?string {
        $val = $this->getBackingStore()->get('localTime');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'localTime'");
    }

    /**
     * Gets the weekdays property value. The weekdays the local time counts on; empty is every day
     * @return array<Weekday>|null
    */
    public function getWeekdays(): ?array {
        $val = $this->getBackingStore()->get('weekdays');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, Weekday::class);
            /** @var array<Weekday>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'weekdays'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('form', $this->getForm());
        $writer->writeStringValue('localTime', $this->getLocalTime());
        $writer->writeCollectionOfEnumValues('weekdays', $this->getWeekdays());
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
     * Sets the form property value. The form property
     * @param WaitUntilTimeOfDay_form|null $value Value to set for the form property.
    */
    public function setForm(?WaitUntilTimeOfDay_form $value): void {
        $this->getBackingStore()->set('form', $value);
    }

    /**
     * Sets the localTime property value. The local time of day
     * @param string|null $value Value to set for the localTime property.
    */
    public function setLocalTime(?string $value): void {
        $this->getBackingStore()->set('localTime', $value);
    }

    /**
     * Sets the weekdays property value. The weekdays the local time counts on; empty is every day
     * @param array<Weekday>|null $value Value to set for the weekdays property.
    */
    public function setWeekdays(?array $value): void {
        $this->getBackingStore()->set('weekdays', $value);
    }

}
