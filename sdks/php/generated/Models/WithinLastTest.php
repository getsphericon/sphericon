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
 * A test of a moment: within the last `days` days up to now, so a moment still to come is notwithin. A moment is read as for the moment test.
*/
class WithinLastTest implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WithinLastTest and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WithinLastTest
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WithinLastTest {
        return new WithinLastTest();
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
     * Gets the days property value. The window, in days back from now
     * @return int|null
    */
    public function getDays(): ?int {
        $val = $this->getBackingStore()->get('days');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'days'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'days' => fn(ParseNode $n) => $o->setDays($n->getIntegerValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(WithinLastTest_kind::class)),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return WithinLastTest_kind|null
    */
    public function getKind(): ?WithinLastTest_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof WithinLastTest_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('days', $this->getDays());
        $writer->writeEnumValue('kind', $this->getKind());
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
     * Sets the days property value. The window, in days back from now
     * @param int|null $value Value to set for the days property.
    */
    public function setDays(?int $value): void {
        $this->getBackingStore()->set('days', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param WithinLastTest_kind|null $value Value to set for the kind property.
    */
    public function setKind(?WithinLastTest_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

}
