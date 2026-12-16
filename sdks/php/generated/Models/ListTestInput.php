<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A test that holds when at least one element of a list passes the whole filter.Separate list tests may match different elements. A missing key, a value that is nota list, or an empty list fails the test.
*/
class ListTestInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ListTestInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ListTestInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ListTestInput {
        return new ListTestInput();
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
            'filter' => fn(ParseNode $n) => $o->setFilter($n->getObjectValue([ElementFilterInput::class, 'createFromDiscriminatorValue'])),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(ListTestInput_kind::class)),
        ];
    }

    /**
     * Gets the filter property value. The tests one list element must pass. The filter can group scalar tests and negate a group.
     * @return ElementFilterInput|null
    */
    public function getFilter(): ?ElementFilterInput {
        $val = $this->getBackingStore()->get('filter');
        if (is_null($val) || $val instanceof ElementFilterInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'filter'");
    }

    /**
     * Gets the kind property value. The kind property
     * @return ListTestInput_kind|null
    */
    public function getKind(): ?ListTestInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof ListTestInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('filter', $this->getFilter());
        $writer->writeEnumValue('kind', $this->getKind());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the filter property value. The tests one list element must pass. The filter can group scalar tests and negate a group.
     * @param ElementFilterInput|null $value Value to set for the filter property.
    */
    public function setFilter(?ElementFilterInput $value): void {
        $this->getBackingStore()->set('filter', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param ListTestInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?ListTestInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

}
